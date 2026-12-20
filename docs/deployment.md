# Deploy LifeMetrics free with Render and Neon

This app can run on Render's free web-service tier with a Neon free PostgreSQL
database. Free plans can be suspended, sleep, or have usage limits. Expect the
first request after inactivity to take longer.

## 1. Create or choose a Neon database

Use a Neon project/database created specifically for LifeMetrics, or a dedicated
branch in an existing project. From the Neon dashboard:

1. Open **Connect**.
2. Copy the connection string.
3. Prefer the `DATABASE_URL` form that includes `sslmode=require`.
4. Keep the password in a secret manager or Render environment variable.

Do not put the Neon password in source code or commit it in `.env`.

## Local development

The server automatically loads `.env` from the repository root when started with
`go run ./cmd/server` or `make start`. Keep this file local and ignored by Git.
Set a local PostgreSQL connection for development:

```dotenv
DATABASE_URL=postgres://postgres:password@localhost:5432/Lifemetrics
PORT=8080
LIFEMETRICS_JWT_SECRET=local-development-secret
```

Switch the same `DATABASE_URL` line to the Neon connection string when testing
against Neon. Existing shell environment variables take precedence over values
from `.env`, which makes deployments and CI reliable. `.env.example` shows all
optional variables without real credentials.

## 2. Configure Google OAuth

Create or update the Google OAuth Web client:

1. Add the Render HTTPS callback URL:
   `https://<your-service>.onrender.com/health/google/callback`
2. Set `GOOGLE_REDIRECT_URL` to that exact callback URL.
3. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in Render.

Google credentials and consent-screen restrictions may require verification
before broader Google account access is allowed.

## 3. Deploy with Render

This repository includes `render.yaml`. In Render:

1. Open **New** -> **Blueprint**.
2. Connect `Kavibharathi-K/LifeMetrics`.
3. Select the `lifemetrics` service/branch.
4. Enter secret environment values:
   - `DATABASE_URL`
   - `LIFEMETRICS_JWT_SECRET` (a generated random value is preferred)
   - `GOOGLE_CLIENT_ID`
   - `GOOGLE_CLIENT_SECRET`
   - `GOOGLE_REDIRECT_URL`
   - `USDA_API_KEY` when USDA search is needed
   - SMTP variables when workout reminder email is enabled

The blueprint builds with:

```sh
go build -o bin/server ./cmd/server
```

and starts:

```sh
./bin/server
```

Render supplies `PORT`; the server binds `0.0.0.0:<PORT>`.

Alternatively, use an existing Render web service and set:

- Runtime: **Go**
- Build command: `go build -o bin/server ./cmd/server`
- Start command: `./bin/server`
- Health check: `/`

## 4. Verify migrations

On first startup, LifeMetrics applies files from `migrations/tables` and then
`migrations/procs` in lexical order. Successful migrations are recorded in
`schema_migrations`.

After deployment:

1. Watch Render logs until “All migrations completed” appears.
2. Open `/login` on the Render URL.
3. Register or log in.
4. Connect Google Health.
5. Use the Health page to test manual sync.
6. Verify rows in Neon using the SQL Editor if needed.

For a fresh database, the migrations create all required tables. Do not manually
create application tables unless migration startup is known to be blocked.

## 5. Exercise the deployed app

Test:

- registration/login
- JWT-protected APIs
- meal logging and timezone-local dates
- USDA search if `USDA_API_KEY` is configured
- workouts and workout settings
- Google OAuth and health sync
- the 30-minute server-side auto-sync setting

The free Render web service is unavailable while spun down and cannot execute
auto-sync in that period. On a paid always-on service, the existing scheduler
continues to claim due users every minute. With an entirely free setup,
background sync is best-effort and may be delayed whenever Render is asleep.

## 6. Credential rotation

The local `.env` previously contained real credentials. Because secrets should
never be committed, rotate:

- `LIFEMETRICS_JWT_SECRET`
- Google OAuth client secret
- USDA API key
- SMTP app password

After rotating, update Render environment variables and restart the service.

## Troubleshooting

### Debug logs

The server writes UTC timestamps and component/event fields for startup,
migrations, database operations, route requests, authentication, Google Health,
USDA, SMTP, and schedulers. Every HTTP request also receives an
`X-Request-ID` response header and matching request-start/request-completion
log entries.

Search Render logs by stable fields, for example:

```text
component=google_health
component=auth
component=migrations event=migration_failed
component=http request_id=<id>
```

Logs intentionally do not include JWT tokens, OAuth or refresh tokens, SMTP
passwords, USDA API keys, or passwords from request bodies.

### Database connection fails

- Confirm `DATABASE_URL` contains the Neon host and password.
- Confirm the Neon project is active and the database/branch exists.
- Neon must accept connections over TLS. The URL should include
  `sslmode=require`.
- Confirm Neon IP restrictions, if enabled, allow the Render service.

### Google OAuth redirect mismatch

- `GOOGLE_REDIRECT_URL` must exactly match an authorized redirect URI.
- The deployed host must use HTTPS.
- The state is stored in PostgreSQL, so the callback must reach the same
  database and user-service deployment.

### Migration fails

- Read the first migration filename and SQL error in Render logs.
- Do not repeat table creation manually. Fix the migration or restore the
  intended database state, then redeploy.
- Existing database migrations should be upgraded transactionally. The
  migration runner records a version only after SQL succeeds.

### Service spins down

Render free web services may sleep on inactivity. Redeploy/upgrade or accept
delayed first requests and paused schedulers.
