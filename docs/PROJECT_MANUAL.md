# LifeMetrics Project Manual

LifeMetrics is a Go web application for personal nutrition, workout planning,
and Google Health activity, sleep, and vitals tracking. This document describes
the current implementation in the repository. It is not a product roadmap:
where database objects exist but are not called by current application flows,
that distinction is noted.

## Contents

1. [Architecture](#architecture)
2. [Project structure](#project-structure)
3. [Run and configure](#run-and-configure)
4. [Authentication and API conventions](#authentication-and-api-conventions)
5. [HTTP API reference](#http-api-reference)
6. [Web pages and user flows](#web-pages-and-user-flows)
7. [Database design](#database-design)
8. [Health sync behavior](#health-sync-behavior)
9. [Migrations and database procedures](#migrations-and-database-procedures)
10. [Tests and maintenance](#tests-and-maintenance)
11. [Implementation notes and limitations](#implementation-notes-and-limitations)

## Architecture

```text
Browser
  ├─ Go HTML templates (initial page structure)
  ├─ CSS and page-specific JavaScript (interactions and charts)
  └─ JSON requests with a Bearer JWT
         │
         ▼
Go server (net/http + Chi router)
  ├─ service handlers and repositories
  ├─ PostgreSQL stored functions/procedures
  ├─ Google Health API (OAuth 2.0)
  ├─ USDA FoodData Central API
  └─ SMTP (scheduled workout email)
         │
         ▼
PostgreSQL
```

The server starts from `cmd/server/main.go`. Startup connects to PostgreSQL,
runs table migrations and then stored-procedure migrations, registers API and
page routes, starts the workout-email and health-auto-sync schedulers, and
serves HTTP on port `8080`.

The browser sends API calls through `assets/static/js/api.js`. Authenticated
requests read the JWT from `localStorage` key `token` and send
`Authorization: Bearer <token>`. Page scripts are loaded in
`assets/templates/partials/scripts.html`.

## Project structure

```text
.
├── .gitignore
├── Makefile
├── go.mod
├── go.sum
├── render.yaml
├── .env.example
├── docs/
│   ├── configuration.md
│   ├── deployment.md
│   └── PROJECT_MANUAL.md
├── cmd/server/
│   ├── main.go
│   ├── pages.go
│   └── pages_test.go
├── database/
│   ├── postgres.go
│   └── migrate.go
├── migrations/
│   ├── tables/
│   │   ├── 000_create_schema_migrations.sql
│   │   ├── 001_create_foods.sql
│   │   ├── 002_create_meals.sql
│   │   ├── 003_create_meal_items.sql
│   │   ├── 004_update_meal_item.sql
│   │   ├── 005_create_user_metrics.sql
│   │   ├── 006_alter_meal_items.sql
│   │   ├── 007_create_workout_schedules.sql
│   │   ├── 008_add_workout_email_settings.sql
│   │   ├── 009_create_workout_email_settings.sql
│   │   ├── 010_remove_workout_schedule_email_columns.sql
│   │   ├── 011_create_users.sql
│   │   ├── 012_add_workout_user_ownership.sql
│   │   ├── 013_create_health_connections.sql
│   │   ├── 014_create_ouath_states.sql
│   │   ├── 015_create_health_daily_activity.sql
│   │   ├── 016_create_health_daily_vitals.sql
│   │   ├── 017_create_health_sleep_sessions.sql
│   │   ├── 018_create_health_sleep_stages.sql
│   │   ├── 019_create_health_sleep_out_of_bed_segments.sql
│   │   ├── 020_create_health_workouts.sql
│   │   ├── 021_create_health_body_metrics.sql
│   │   ├── 022_create_health_sync_runs.sql
│   │   ├── 023_scope_legacy_user_data.sql
│   │   └── 024_create_health_auto_sync_settings.sql
│   └── procs/
│       ├── add_health_oauth_state.sql
│       ├── add_meal_item.sql
│       ├── add_meal_item_measurement_type.sql
│       ├── add_users.sql
│       ├── create_food.sql
│       ├── create_user_metrics.sql
│       ├── create_workout_schedule.sql
│       ├── create_workout_schedule_exercise.sql
│       ├── delete_health_oauth_state.sql
│       ├── delete_workout_schedule.sql
│       ├── get_daily_activity.sql
│       ├── get_daily_sleep.sql
│       ├── get_daily_vitals.sql
│       ├── get_food_by_id.sql
│       ├── get_health_connection.sql
│       ├── get_health_oauth_state.sql
│       ├── get_meal_items_by_user_date.sql
│       ├── get_meals_by_date.sql
│       ├── get_today_nutrition.sql
│       ├── get_workout_email_settings.sql
│       ├── get_workout_email_users.sql
│       ├── get_workout_schedule_by_day.sql
│       ├── health_body_metrics_upsert.sql
│       ├── health_daily_activity_get_by_date.sql
│       ├── health_daily_activity_upsert.sql
│       ├── health_daily_vitals_upsert.sql
│       ├── health_sleep_out_of_bed_add.sql
│       ├── health_sleep_session_upsert.sql
│       ├── health_sleep_stage_add.sql
│       ├── health_sleep_stage_upsert.sql
│       ├── health_sync_run_add.sql
│       ├── health_sync_run_complete.sql
│       ├── health_workout_upsert.sql
│       ├── list_food.sql
│       ├── list_workout_schedules.sql
│       ├── refresh_workout_email_settings.sql
│       ├── sync_workout_schedule_procs.sql
│       ├── update_food.sql
│       ├── update_workout_email_settings.sql
│       ├── update_workout_schedule.sql
│       ├── upsert_health_connection.sql
│       ├── user_get_by_email.sql
│       ├── user_metrics_add_fiber_goal.sql
│       ├── usermetrics_getlatest.sql
│       ├── usermetrics_getlatest_scoped.sql
│       └── workout_email_settings_scoped.sql
├── services/
│   ├── auth/
│   │   ├── auth.go
│   │   ├── auth_db.go
│   │   ├── handler.go
│   │   ├── jwt.go
│   │   ├── middleware.go
│   │   └── routes.go
│   ├── food/
│   │   ├── food.go
│   │   ├── food_db.go
│   │   ├── routes.go
│   │   └── routes_test.go
│   ├── health/
│   │   ├── activity.go
│   │   ├── auto_sync_scheduler.go
│   │   ├── google_health.go
│   │   ├── google_health_test.go
│   │   ├── handler.go
│   │   ├── health_db.go
│   │   ├── oauth.go
│   │   ├── routes.go
│   │   ├── sleep.go
│   │   ├── token.go
│   │   ├── token_test.go
│   │   ├── vitals.go
│   │   └── vitals_test.go
│   ├── meal/
│   │   ├── meal.go
│   │   ├── meal_db.go
│   │   └── routes.go
│   ├── meal_item/
│   │   ├── meal_item.go
│   │   ├── meal_item_db.go
│   │   └── routes.go
│   ├── timezone/
│   │   ├── date.go
│   │   └── date_test.go
│   ├── usda/
│   │   ├── client.go
│   │   ├── client_test.go
│   │   ├── dto.go
│   │   ├── handler.go
│   │   ├── mapper.go
│   │   ├── routes.go
│   │   └── routes_test.go
│   ├── user_metrics/
│   │   ├── routes.go
│   │   ├── user_metrics.go
│   │   ├── user_metrics_db.go
│   │   └── user_metrics_test.go
│   └── workout/
│       ├── email_service.go
│       ├── routes.go
│       ├── workout.go
│       ├── workout_db.go
│       ├── workout_scheduler.go
│       └── workout_service.go
├── assets/
│   ├── templates/
│   │   ├── emails/workout_schedule.html
│   │   ├── food.html
│   │   ├── goals.html
│   │   ├── health.html
│   │   ├── home.html
│   │   ├── layout.html
│   │   ├── login.html
│   │   ├── partials/navbar.html
│   │   ├── partials/scripts.html
│   │   ├── partials/submenu.html
│   │   ├── register.html
│   │   └── workout.html
│   └── static/
│       ├── css/styles.css
│       └── js/
│           ├── api.js
│           ├── app.js
│           ├── authGuard.js
│           ├── theme.js
│           ├── components/mealCard.js
│           ├── components/progressBar.js
│           ├── pages/foods.js
│           ├── pages/goals.js
│           ├── pages/healthActivity.js
│           ├── pages/healthOverview.js
│           ├── pages/healthSleep.js
│           ├── pages/healthVitals.js
│           ├── pages/login.js
│           ├── pages/meals.js
│           ├── pages/register.js
│           ├── pages/today.js
│           ├── pages/workouts.js
│           ├── services/authService.js
│           ├── services/foodsService.js
│           ├── services/goalsService.js
│           ├── services/healthService.js
│           ├── services/mealsService.js
│           └── services/workoutsService.js
├── postman/LifeMetrics-Health.postman_collection.json
└── tools/
    └── formatgo/
        ├── main.go
        └── testdata/sample.go
```

Local-only `.env` and operating-system `.DS_Store` files are intentionally
excluded from this inventory; secrets must not be copied into documentation.

### Browser JavaScript files

| Area | Files | Responsibility |
|---|---|---|
| Shared | `api.js`, `app.js`, `authGuard.js`, `theme.js` | API transport, page bootstrapping, auth checks, theme preference |
| API wrappers | `services/authService.js`, `foodsService.js`, `goalsService.js`, `healthService.js`, `mealsService.js`, `workoutsService.js` | Browser-facing functions for server endpoints |
| Food and meals | `pages/foods.js`, `pages/meals.js`, `components/mealCard.js` | Food library, USDA-assisted entry, meal logging and meal history |
| Home and goals | `pages/today.js`, `pages/goals.js`, `components/progressBar.js` | Nutrition summary, goal entry and progress UI |
| Workout | `pages/workouts.js` | Weekly schedules, exercises, reminder preferences |
| Health | `pages/healthOverview.js`, `healthActivity.js`, `healthSleep.js`, `healthVitals.js` | Health connection, synchronization, histories, selected-day detail, trends |

### Templates

`layout.html` supplies the common document, navbar, submenu, and script partial.
`health.html` contains the Overview, Activity, Sleep, and Vitals sections; Go
template conditionals select the requested section. Food and Meals share
`food.html`; the other main templates are `home.html`, `goals.html`,
`workout.html`, `login.html`, and `register.html`.

## Run and configure

For a free Render web-service and Neon PostgreSQL deployment, also see
[`deployment.md`](./deployment.md).

### Local startup

```sh
make start
```

For local development, copy `.env.example` to `.env` and set
`DATABASE_URL` to the local PostgreSQL DSN. The server automatically loads
`.env`; deployed environments should provide `DATABASE_URL` and secrets
directly. To test against Neon locally, replace only `DATABASE_URL` with the
Neon SSL connection string. Existing process environment variables take
precedence over `.env`.

The server listens on port `8080`. PostgreSQL must be reachable and the server
process needs the environment variables described below. `make format-go` runs
the repository's Go formatter helper.

### Environment variables used by application code

| Variable | Used for | Required when |
|---|---|---|
| `LIFEMETRICS_JWT_SECRET` | Sign and validate HS256 JWTs | Register/login and all authenticated APIs |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | Connecting Google Health |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | OAuth code exchange/token refresh |
| `GOOGLE_REDIRECT_URL` | Google OAuth callback URL | Connecting Google Health; must match Google configuration |
| `USDA_API_KEY` | USDA FoodData Central search | Searching USDA foods |
| `SMTP_HOST` | SMTP server hostname | Sending workout reminder email |
| `SMTP_PORT` | SMTP server port | Sending workout reminder email |
| `SMTP_USERNAME` | SMTP login | SMTP servers requiring authentication |
| `SMTP_PASSWORD` | SMTP password | SMTP servers requiring authentication |
| `SMTP_FROM_EMAIL` | Sender address | Sending workout reminder email |
| `SMTP_FROM_NAME` | Sender display name | Sending workout reminder email |

See [`configuration.md`](./configuration.md) for the USDA key warning. Do not
commit `.env`, OAuth credentials, JWT secrets, SMTP credentials, or API keys.
The current PostgreSQL DSN is hard-coded in `database/postgres.go`; configure
that connection safely before deploying outside the expected local setup.

## Authentication and API conventions

### JWT flow

1. `POST /auth/register` stores a bcrypt password hash.
2. `POST /auth/login` checks the password and returns a JWT.
3. The JWT uses HS256, includes `user_id`, and expires after 24 hours.
4. Protected APIs require `Authorization: Bearer <token>`.
5. `auth.AuthMiddleware` verifies the signature/expiry and attaches the user ID
   to request context. Repositories use that ID to scope user-owned records.

Registration and login are public. The Google OAuth callback is also public
because it is called by Google; it validates a short-lived, single-use state
record that is tied to the initiating LifeMetrics user.

Most successful API responses are JSON. Validation errors commonly use
`400 Bad Request`; missing/invalid authentication is `401`; missing requested
rows are `404` or `204` depending on endpoint; database/provider failures use
`500`, `502`, or `503` depending on the handler.

## HTTP API reference

All paths below are relative to the application origin, e.g.
`http://localhost:8080`. Unless marked **Public/OAuth callback**, send the
Bearer JWT.

### Authentication

| Method and path | Request | Purpose and response |
|---|---|---|
| `POST /auth/register` | JSON `{ "email": "...", "password": "..." }` | Lowercases/trims email, requires both fields and password length ≥ 8, hashes with bcrypt, creates account. Returns `{user_id,email}`. |
| `POST /auth/login` | JSON `{ "email": "...", "password": "..." }` | Verifies bcrypt hash and returns `{user_id,email,token}`. Invalid credentials return `401`. |

### Foods and USDA search

| Method and path | Request | Purpose and response |
|---|---|---|
| `POST /foods/addfood` | Food JSON: `name`, `measurement_type`, `base_quantity`, `calories`, `protein`, `carbs`, `fat`, `fiber` | Adds a food to the shared catalog (the `foods` table has no `user_id` column). Returns created food JSON, `201`. |
| `GET /foods/listfoods` | — | Returns food catalog as an array. |
| `GET /foods/getfood/{food_id}` | Path ID | Returns a food entry. |
| `POST /foods/updatefood/{food_id}` | Food JSON | Updates food nutrient/base-unit fields. The current API uses `POST` for this update. |
| `GET /usda/searchfoods?query={text}` | Required `query` parameter | Searches USDA FoodData Central, maps nutrient IDs to calories/protein/carbs/fat/fiber, and returns suggestions normalized to 100 grams. Needs `USDA_API_KEY`; upstream failure returns `502`. |

### Meals and meal items

| Method and path | Request | Purpose and response |
|---|---|---|
| `POST /mealitems/addmealitem` | JSON `{meal_type,food_name,quantity,measurement_type,time_zone}` | Logs food for today's date in the supplied IANA timezone. Meal types: `breakfast`, `lunch`, `dinner`, `snack` (`snacks` is normalized). Quantity must be positive; measurement type must match the food base unit. Adds to an existing same-day/type meal and combines repeated food rows. Returns `201` with the logged date and item details. |
| `GET /mealitems/getMealItem` | — | Returns the authenticated user's meal items, newest first. |
| `GET /meals/gettodaynutrition?time_zone={IANA zone}` | Required `time_zone` | Returns calorie and macro/fiber totals for the user's current local date. |
| `GET /meals/getmealsbydate?date=YYYY-MM-DD` | Optional `date`; when omitted, required `time_zone` | Returns breakfast/lunch/dinner/snack foods and totals, plus `daily_totals`. Dates are calendar dates; timezone is used to calculate the current date only when `date` is omitted. |

The meal item procedure scales nutrients as
`logged quantity / food base_quantity * food nutrient value`. For example, a
food defined per 100 grams uses factor `quantity / 100`. Logged meal ownership is
scoped via the parent meal's `user_id`.

### User metrics and nutrition goals

| Method and path | Request | Purpose and response |
|---|---|---|
| `POST /usermetrics/addusermetrics` | JSON fields `age`, `gender`, `height_cm`, `weight_kg`, `activity_level`; optional `fiber_goal` | Validates profile data, calculates maintenance calories using Mifflin-St Jeor plus activity multiplier, calculates protein/carbs/fat targets, and appends a metrics snapshot. `gender`: `male` or `female`; activity: `sedentary`, `lightly_active`, `moderately_active`, `very_active`, `extra_active`; fiber defaults to 35 g. Returns calculated goals. |
| `GET /usermetrics/getlatestusermetrics` | — | Returns the newest profile/goals row for the authenticated user. Returns `204` if none exists. |

Macro target calculation: protein is 2 g per kg body weight; fat is 25% of
maintenance calories divided by 9 kcal/g; carbohydrates are 45% divided by
4 kcal/g. User metrics are historical snapshots; latest row wins.

### Workouts

`day_of_week` uses ISO numbering: Monday `1` through Sunday `7`.

| Method and path | Request | Purpose and response |
|---|---|---|
| `GET /workouts/email-settings` | — | Gets authenticated user's reminder email and `HH:MM` send time. Empty settings return an empty settings object. |
| `PUT /workouts/email-settings` | JSON `{ "email":"...", "email_time":"HH:MM" }` | Saves email/time together, or clears both with empty strings. |
| `GET /workouts/schedules` | — | Lists user's weekly schedules with ordered exercises. |
| `GET /workouts/schedules/{day_of_week}` | Day 1–7 | Returns that day's schedule; `404` if no schedule exists. |
| `POST /workouts/schedules` | JSON `{day_of_week,workout_name,exercises:[...]}` | Creates schedule and ordered exercise rows. Returns `201`. |
| `PUT /workouts/schedules/{workout_schedule_id}` | JSON `{day_of_week,workout_name,exercises:[...]}` | Updates a schedule and its exercises. |
| `DELETE /workouts/schedules/{workout_schedule_id}` | Path ID | Deletes user's schedule and cascaded exercise rows. Returns `204`; `404` when not found. |
| `POST /workouts/schedules/{workout_schedule_id}/exercises` | JSON `{exercise_name,exercise_order?}` | Adds one exercise to a schedule. Returns `201`. |

Duplicate schedule weekdays or exercise ordering return `409`; invalid data
returns `400`. Workout reminder emails are checked by a process that runs every
minute and sends a message when the configured time matches the server's local
time.

### Google Health connection, sync, and data

Every endpoint below is under `/health/google`. All endpoints require a JWT
except `/callback`. OAuth callback requires Google's `state` and `code`
parameters; it validates and consumes the stored state, exchanges the code, and
stores tokens.

| Method and path | Request | Purpose and response |
|---|---|---|
| `GET /health/google/connect` | Authenticated; `Accept: application/json` optional | Begins Google OAuth. JSON clients get `{authorization_url}`; normal browser requests are redirected to Google. |
| `GET /health/google/callback` | **Public/OAuth callback**; Google query `state`, `code` (or `error`) | Completes OAuth; redirects to `/health?google_health=connected`. |
| `GET /health/google/test-token` | — | Refreshes/checks saved token; returns plain-text success or error. |
| `GET /health/google/connection` | — | Returns connection status, provider and expiry. May return `reauthorization_required` when token cannot be refreshed. |
| `GET /health/google/auto-sync` | — | Reads current user setting: `enabled`, `last_sync_at`, and `connected`. `connected` means a saved connection row exists; this GET does not validate the token. |
| `PUT /health/google/auto-sync` | JSON `{ "enabled": true|false }` | Enables/disables persistent automatic syncing. Enabling requires a working Google Health authorization; otherwise `409`. Disabling remains allowed when a connection is missing. |
| `POST /health/google/sync-daily-activity` | — | Manually fetches today's activity rollups and stores daily activity. |
| `POST /health/google/sync-daily-vitals` | — | Manually fetches resting heart rate, HRV, and heart-rate zone rollup. |
| `POST /health/google/sync-sleep` | — | Manually fetches and upserts sleep sessions/stages for the previous night. |
| `GET /health/google/get-daily-activity?date=YYYY-MM-DD` | Required date | Returns one day's activity or `404`. |
| `GET /health/google/get-activity-history?from=YYYY-MM-DD&to=YYYY-MM-DD` | Required inclusive date range | Returns daily activity history. |
| `GET /health/google/get-activity-trends?period=week\|month` | Required period | Returns current/previous activity metrics and percentage comparison. |
| `GET /health/google/get-daily-vitals?date=YYYY-MM-DD` | Required date | Returns a day's vitals or `404`. |
| `GET /health/google/get-vitals-history?from=YYYY-MM-DD&to=YYYY-MM-DD` | Required inclusive date range | Returns daily vitals history. |
| `GET /health/google/get-vitals-trends?period=week\|month` | Required period | Returns current/previous vitals and zone averages/comparisons. |
| `GET /health/google/get-daily-sleep?date=YYYY-MM-DD` | Required date | Returns sleep sessions whose local sleep date is the requested date. |
| `GET /health/google/get-sleep-history?from=YYYY-MM-DD&to=YYYY-MM-DD` | Required date range | Returns sessions and sleep summary fields across dates. |
| `GET /health/google/get-sleep-trends?period=week\|month` | Period defaults to `week` | Returns sleep averages/trends and comparison data. |

Health reads and syncs are always user-scoped. The application currently uses
`Asia/Kolkata` for health day boundaries and sleep date interpretation. See
[Health sync behavior](#health-sync-behavior) for automated sync scheduling.

### Common JSON data structures

These are representative response shapes; database IDs and timestamps are
included where the Go model exposes them.

```json
{
  "food_id": 12,
  "name": "Oats",
  "measurement_type": "gram",
  "base_quantity": 100,
  "calories": 389,
  "protein": 16.9,
  "carbs": 66.3,
  "fat": 6.9,
  "fiber": 10.6,
  "created_at": "2026-01-01T10:00:00Z"
}
```

```json
{
  "breakfast": {
    "meal_id": 41,
    "foods": [
      {
        "food_id": 12,
        "name": "Oats",
        "quantity": 50,
        "unit": "gram",
        "calories": 194.5,
        "protein": 8.45,
        "carbs": 33.15,
        "fat": 3.45,
        "fiber": 5.3
      }
    ],
    "totals": {
      "calories": 194.5,
      "protein": 8.45,
      "carbs": 33.15,
      "fat": 3.45,
      "fiber": 5.3
    }
  },
  "lunch": {
    "meal_id": 0,
    "foods": [],
    "totals": {"calories": 0, "protein": 0, "carbs": 0, "fat": 0, "fiber": 0}
  },
  "dinner": {
    "meal_id": 0,
    "foods": [],
    "totals": {"calories": 0, "protein": 0, "carbs": 0, "fat": 0, "fiber": 0}
  },
  "snack": {
    "meal_id": 0,
    "foods": [],
    "totals": {"calories": 0, "protein": 0, "carbs": 0, "fat": 0, "fiber": 0}
  },
  "daily_totals": {
    "calories": 194.5,
    "protein": 8.45,
    "carbs": 33.15,
    "fat": 3.45,
    "fiber": 5.3
  }
}
```

```json
{
  "age": 30,
  "gender": "female",
  "height_cm": 165,
  "weight_kg": 62,
  "activity_level": "moderately_active",
  "maintenance_calories": 2100,
  "protein_goal": 124,
  "carb_goal": 236,
  "fat_goal": 58,
  "fiber_goal": 35
}
```

Workout schedule responses contain `workout_schedule_id`, `day_of_week`,
`workout_name`, an `exercises` array (`workout_schedule_exercise_id`,
`exercise_name`, `exercise_order`), and created/updated timestamps. Activity
rows contain `date`, `steps`, `distance_meters`, `active_energy_kcal`,
`total_calories_kcal`, and `active_minutes`. Vitals rows contain `date`,
`resting_heart_rate_bpm`, `hrv_ms`, and `heart_rate_zone_1_minutes` through
`heart_rate_zone_5_minutes`; the measurement fields are nullable. Sleep session
rows contain session ID/source point ID, start/end/duration, main-sleep/nap
flags, sleep summary minute fields, and a `stages` array.

### HTML page routes

| Method and path | Page |
|---|---|
| `GET /` | Home / Today's nutrition |
| `GET /login` | Login |
| `GET /register` | Account registration |
| `GET /food` | Available Foods |
| `GET /meals` | Meal log/history |
| `GET /goals` | User metrics and nutrition goals |
| `GET /workout` | Weekly workout schedule and reminders |
| `GET /health` | Health Overview |
| `GET /health/activity` | Health Activity |
| `GET /health/sleep` | Health Sleep |
| `GET /health/vitals` | Health Vitals |
| `GET /static/*` | Static JS/CSS files |

Unsupported `/health/{section}` values return `404`.

## Web pages and user flows

### Shared layout

- Navbar links: Home, Food, Workout, Health.
- Home submenu: Today, Goals.
- Food submenu: Meals, Available Foods.
- Health submenu: Overview, Activity, Sleep, Vitals.
- The page body has a `data-subpage` value. `app.js` uses it to initialize the
  corresponding script and redirects protected page views to `/login` when
  there is no local token.
- `styles.css` provides shared card, form, chart, theme and responsive styles.

### Home / Today

Shows calories, protein, carbs, fat, and fiber progress for the current
timezone-local day, using the latest saved nutrition targets. Progress UI is
not rendered against goals until a metrics row exists.

### Goals

Collects age, gender, height, weight, activity level, and fiber target. Saving
stores a new user metrics snapshot; the backend calculates calorie and macro
targets. Empty goals are a normal `204` result and the page offers onboarding
feedback.

### Food and Meals

- **Available Foods:** displays saved foods, allows adding/updating foods, and
  supports USDA search to prefill a 100 g food suggestion.
- **Meals:** selects meal type, food, amount, unit, and browser timezone; logs
  the current local date and displays meals by date with totals.
- Nutrient data is stored per food's declared base quantity and scaled when
  added to the meal.

### Workout

Shows a weekly schedule, with exercises ordered within each day. Users can
create/update/delete schedules, add exercises, and configure email and time
for reminders. The server scheduler checks every minute; emails use configured
SMTP environment settings.

### Health Overview

Shows selected-day steps, energy, heart rate, HRV, sleep duration, an activity
chart and a sleep-stage summary. Date navigation cannot advance beyond today.
The page provides a manual “Sync health data” button and an auto-sync switch in
the Google Health connection row. The switch is only available after a valid
connection is established.

### Health Activity

Shows current-period activity totals/averages, compares with the previous
period, renders a selectable daily chart and details for the selected date.

### Health Sleep

Shows sleep period averages/comparisons, daily sleep chart, selected night
timeline, stage totals, bedtime/wake time and naps when available.

### Health Vitals

Shows resting heart rate, HRV, available heart-rate zone measurements,
period averages/comparisons, and selectable daily history. Missing zone values
remain absent rather than being fabricated.

### Login and registration

Registration and login pages use the auth API. Successful login stores the JWT
in browser `localStorage`; logout clears it and returns to login.

## Database design

PostgreSQL is the source of truth. Table migrations run in lexical order before
procedure migrations. `schema_migrations.version` records successfully applied
filenames. User-owned tables reference `users(id)` with cascading deletion
unless described otherwise.

### Nutrition and user tables

| Table | Columns and purpose |
|---|---|
| `schema_migrations` | `version` text primary key; migration-runner bookkeeping. |
| `users` | `id BIGSERIAL` PK; `email TEXT NOT NULL UNIQUE`; `password_hash TEXT NOT NULL`; `created_at`, `updated_at TIMESTAMP NOT NULL`. Password is a bcrypt hash, not plaintext. |
| `foods` | `food_id INT GENERATED ALWAYS AS IDENTITY` PK; `name VARCHAR(150)`; `measurement_type VARCHAR(20)`; `base_quantity DECIMAL(10,2)`; calories/protein/carbs/fat/fiber `DECIMAL(10,2)`; `created_at TIMESTAMP`. Nutrients describe the base quantity. No per-user owner column in current schema. |
| `meals` | `meal_id INT GENERATED ALWAYS AS IDENTITY` PK; `user_id BIGINT NOT NULL` FK; `meal_date DATE`; `meal_type VARCHAR(20)`; total calories/protein/carbs/fat/fiber `DECIMAL(10,2) DEFAULT 0`; `created_at TIMESTAMP`. |
| `meal_items` | `meal_item_id INT GENERATED ALWAYS AS IDENTITY` PK; `meal_id INT NOT NULL` FK with cascade; `food_id INT`; `quantity` and cached item calories/protein/carbs/fat/fiber `DECIMAL(10,2)`; `meal_type VARCHAR(20)` and `food_name VARCHAR(150)` legacy fields; `created_at TIMESTAMP`; unique `(meal_id, food_id)`. Access is scoped through parent `meals.user_id`. |
| `user_metrics` | `id SERIAL` PK; `user_id BIGINT NOT NULL` FK; `age INT`; `gender TEXT`; `height_cm`, `weight_kg DECIMAL(5,2)`; `activity_level TEXT`; maintenance calories/protein/carbs/fat/fiber goals `INT`; `fiber_goal DEFAULT 35`; `created_at TIMESTAMP`. Rows are snapshots; latest by timestamp/id is active. |

### Workouts

| Table | Columns and purpose |
|---|---|
| `workout_schedules` | `workout_schedule_id INT` identity PK; `user_id BIGINT NOT NULL` FK; `day_of_week SMALLINT` (1–7); `workout_name VARCHAR(100)`; `created_at`, `updated_at TIMESTAMP`; unique `(user_id, day_of_week)`. |
| `workout_schedule_exercises` | `workout_schedule_exercise_id INT` identity PK; `workout_schedule_id INT NOT NULL` FK with cascade; `exercise_name VARCHAR(150)`; `exercise_order INT`; timestamps; unique `(workout_schedule_id, exercise_order)`. |
| `workout_email_settings` | `user_id BIGINT` PK/FK; `email VARCHAR(254) NOT NULL DEFAULT ''`; `email_time VARCHAR(5) NOT NULL DEFAULT ''`; `updated_at TIMESTAMP`. Former singleton key was removed when records were scoped to users. Empty email/time disables notifications. |

### Google Health

| Table | Columns and purpose |
|---|---|
| `health_connections` | `id BIGSERIAL` PK; `user_id BIGINT NOT NULL` FK; `provider TEXT`; `provider_user_id TEXT`; nullable `access_token`, `refresh_token`; `expires_at TIMESTAMP`; created/updated timestamps; unique `(user_id, provider)`. |
| `health_oauth_states` | `state TEXT` PK; `user_id BIGINT NOT NULL` FK; `expires_at TIMESTAMP NOT NULL`; `created_at TIMESTAMP`. States are short-lived and consumed after callback. |
| `health_daily_activity` | `id BIGSERIAL` PK; `user_id BIGINT`; `activity_date DATE`; nullable `steps BIGINT`, distance/energy/calories/active_minutes `DOUBLE PRECISION`; created/updated timestamps; unique `(user_id, activity_date)`. |
| `health_daily_vitals` | `id BIGSERIAL` PK; `user_id BIGINT`; `vital_date DATE`; nullable resting heart rate, HRV and zone 1–5 minute values (`DOUBLE PRECISION`); timestamps; unique `(user_id, vital_date)`. Null means no source measurement. |
| `health_sleep_sessions` | `id BIGSERIAL` PK; `user_id BIGINT`; `google_data_point_id TEXT`; `start_time`, `end_time TIMESTAMP`; `duration_minutes DOUBLE PRECISION`; sleep type/metadata `TEXT`/`BOOLEAN`; external ID `TEXT`; sleep-summary minute values `DOUBLE PRECISION`; timestamps; unique `(user_id, google_data_point_id)` and end-after-start check. |
| `health_sleep_stages` | `id BIGSERIAL` PK; `sleep_session_id BIGINT NOT NULL` FK with cascade; `stage TEXT NOT NULL`; `start_time`, `end_time TIMESTAMP`; `duration_minutes DOUBLE PRECISION`; `created_at TIMESTAMP`. |
| `health_sleep_out_of_bed_segments` | `id BIGSERIAL` PK; `sleep_session_id BIGINT NOT NULL` FK with cascade; start/end `TIMESTAMP`; duration `DOUBLE PRECISION`; `created_at TIMESTAMP`. |
| `health_workouts` | `id BIGSERIAL` PK; `user_id BIGINT`; `google_data_point_id TEXT`; `workout_type TEXT`; start/end `TIMESTAMP`; duration/distance/energy/heart-rate metrics `DOUBLE PRECISION`; timestamps; unique `(user_id, google_data_point_id)`. |
| `health_body_metrics` | `id BIGSERIAL` PK; `user_id BIGINT`; `google_data_point_id TEXT`; `metric_type TEXT`; `value DOUBLE PRECISION`; `unit TEXT`; `measured_at TIMESTAMP`; timestamps; unique `(user_id, google_data_point_id)`. |
| `health_sync_runs` | `id BIGSERIAL` PK; `user_id BIGINT`; `provider`, `sync_type`, `status TEXT`; start/completed `TIMESTAMP`; `error_message TEXT`; `created_at TIMESTAMP`; status check and user/start index. |
| `health_auto_sync_settings` | `user_id BIGINT` PK/FK; `enabled BOOLEAN NOT NULL DEFAULT FALSE`; `last_attempt_at`, `last_success_at TIMESTAMPTZ`; `updated_at TIMESTAMPTZ`. Stores preference and scheduler checkpoints. |

### Relationships

```text
users
 ├── meals ──< meal_items >── foods
 ├── user_metrics
 ├── workout_schedules ──< workout_schedule_exercises
 ├── workout_email_settings
 ├── health_connections
 ├── health_oauth_states
 ├── health_daily_activity
 ├── health_daily_vitals
 ├── health_sleep_sessions ──< health_sleep_stages
 │                         └─< health_sleep_out_of_bed_segments
 ├── health_workouts
 ├── health_body_metrics
 ├── health_sync_runs
 └── health_auto_sync_settings
```

## Health sync behavior

### Manual sync

The Health Overview's manual button calls the activity, vitals, then sleep sync
endpoints sequentially. Results are reported by category, and successful
records are upserted into their respective health tables.

### Automatic sync

- A user enables/disables the preference from Health → Overview.
- Preferences are stored in `health_auto_sync_settings`; new settings default
  to disabled.
- `StartAutoSyncScheduler` wakes every minute and claims at most four due
  users per batch. A due attempt is one with no previous attempt or a
  `last_attempt_at` at least 30 minutes old.
- Each claimed user's activity, vitals, and sleep sync tasks run sequentially;
  up to four users in that batch can run concurrently.
- The database records `last_attempt_at` when a user is claimed. It records
  `last_success_at` only if all three syncs succeed.
- This is server-side scheduling: it continues while the Go process is running
  and does not depend on the user keeping a browser tab open.

### Google data handling

The app requests OAuth scopes for activity/fitness, health
metrics/measurements, and sleep. Access tokens are refreshed on an HTTP 401;
revoked/invalid grants require the user to reconnect. Activity uses daily
rollups; vitals use daily resting-HR/HRV reads and a daily heart-rate-zone
rollup; sleep reads previous-night sessions and stages. Current Google Health
zone categories map to zones 1–4; zone 5 stays nil when the provider supplies
no such value.
Nap sessions are excluded from storage and all sleep totals, charts, trends,
bedtime/wake-time calculations, and selected-night detail. Only sessions marked
as main sleep are included.

The `health_sync_runs` table and its add/complete procedures are present, but
the current manual and automatic sync code does not insert rows there. This is
why that table can be empty even while the actual health tables are populated.
Likewise, `health_workouts` and `health_body_metrics` schema/procedures exist,
but current dashboard sync flows focus on daily activity, vitals and sleep.

## Migrations and database procedures

`database/migrate.go`:

1. Finds `migrations/tables/*.sql`, sorts filenames, and applies unrecorded
   files in order.
2. Inserts a migration filename into `schema_migrations` only after SQL runs.
3. Repeats for `migrations/procs/*.sql`.

Migrations should be additive and safe for existing installs. `023` scopes
legacy meals, metrics, and workout-email settings to the oldest registered
user; non-conflicting legacy workout schedules formerly attached to account 4
are moved to that user, while weekday conflicts remain with account 4. It
repairs expected foreign keys idempotently. `024` creates auto-sync settings.

Stored SQL routines group by domain:

- **Auth and foods:** `user_add`, `user_get_by_email`, `create_food`,
  `list_foods`, `get_food_by_id`, `update_food`.
- **Meals:** `add_meal_item`, `get_meal_items_by_user_date`,
  `get_meals_by_date`, `get_today_nutrition`.
- **Goals:** `user_metrics_add`, `usermetrics_getlatest`.
- **Workouts:** create/list/get/update/delete schedule and exercise routines,
  plus scoped workout-email settings routines.
- **Health:** OAuth state and connection routines; daily activity/vitals
  upserts/readers; sleep session/stage/out-of-bed routines; health workout,
  body metric and sync-run routines.

## Tests and maintenance

Run the complete Go checks:

```sh
go test ./...
go vet ./...
```

Relevant focused test files include:

- `cmd/server/pages_test.go` — page/template rendering.
- `services/food/routes_test.go` — food route validation.
- `services/health/google_health_test.go`, `token_test.go`,
  `vitals_test.go` — Google API and vitals behavior.
- `services/timezone/date_test.go` — local date/timezone validation.
- `services/usda/client_test.go`, `routes_test.go` — USDA integration/mapping.
- `services/user_metrics/user_metrics_test.go` — goal calculations/validation.

There are also front-end syntax checks using Node, e.g.
`node --check assets/static/js/pages/healthOverview.js`.

### Logging

Production startup configures UTC log timestamps and a shared
`lifemetrics` prefix. HTTP middleware assigns a request ID, adds it to the
response header as `X-Request-ID`, and logs request start/completion with
method, path, status and duration.

Application logs use `component=... event=...` fields and cover startup,
migrations, database pools and queries, authentication, route registration,
page rendering, meals and foods, workouts and SMTP, USDA search, Google Health,
and both schedulers. Secrets and credentials are not logged.

## Implementation notes and limitations

- The database connection string is currently hard-coded in
  `database/postgres.go`; it is not read from an environment variable today.
- Most app tables are user-scoped, but `foods` is currently a shared catalog.
- Some health tables and their SQL procedures are infrastructure not yet
  connected to a user-facing ingestion/display flow.
- `health_sync_runs` is not currently populated by the sync paths.
- Activity, vitals, and sleep day-boundary logic currently uses
  `Asia/Kolkata`; meal logging instead uses the browser-provided IANA timezone.
- The workout reminder scheduler compares against server local time, not an
  individually stored timezone.
- A production deployment should provide TLS, secure secret management,
  backups, database migration review, and an external process supervisor.
