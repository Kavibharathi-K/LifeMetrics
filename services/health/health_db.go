package health

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	DB *pgxpool.Pool
}

const autoSyncBatchSize = 4

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateOAuthState(ctx context.Context, state string, userID int64, expiresAt time.Time) error {
	_, err := r.DB.Exec(ctx, "CALL health_oauth_state_add($1, $2, $3)", state, userID, expiresAt)
	return err
}

func (r *Repository) GetOAuthState(ctx context.Context, state string) (int64, time.Time, error) {
	var userID int64
	var expiresAt time.Time

	err := r.DB.QueryRow(ctx, "SELECT * FROM health_oauth_state_get($1)", state).Scan(&userID, &expiresAt)
	return userID, expiresAt, err
}

func (r *Repository) DeleteOAuthState(ctx context.Context, state string) error {
	_, err := r.DB.Exec(ctx, "CALL health_oauth_state_delete($1)", state)
	return err
}

func (r *Repository) UpsertHealthConnection(ctx context.Context, userID int64, provider string, providerUserID string, accessToken string, refreshToken string, expiresAt time.Time) error {
	_, err := r.DB.Exec(ctx, "CALL health_connection_upsert($1, $2, $3, $4, $5, $6)", userID, provider, providerUserID, accessToken, refreshToken, expiresAt)
	return err
}

func (r *Repository) GetHealthConnection(ctx context.Context, userID int64, provider string) (*HealthConnection, error) {
	connection := &HealthConnection{}
	err := r.DB.QueryRow(ctx, "SELECT * FROM health_connection_get($1, $2)", userID, provider).Scan(&connection.ProviderUserID, &connection.AccessToken, &connection.RefreshToken, &connection.ExpiresAt)
	if err != nil {
		log.Printf("component=health_db event=get_connection_failed user_id=%d provider=%s error=%q", userID, provider, err)
		return nil, err
	}
	log.Printf("component=health_db event=get_connection_succeeded user_id=%d provider=%s", userID, provider)

	return connection, nil
}

type AutoSyncSettings struct {
	Enabled                 bool       `json:"enabled"`
	LastSyncAt              *time.Time `json:"last_sync_at"`
	Connected               bool       `json:"connected"`
	ReauthorizationRequired bool       `json:"reauthorization_required"`
}

func (r *Repository) GetAutoSyncSettings(ctx context.Context, userID int64) (*AutoSyncSettings, error) {
	settings := &AutoSyncSettings{}
	var lastSyncAt pgtype.Timestamptz
	err := r.DB.QueryRow(ctx, `
		SELECT COALESCE(settings.enabled, FALSE), settings.last_success_at
		FROM (SELECT $1::BIGINT AS user_id) requested_user
		LEFT JOIN health_auto_sync_settings settings
		  ON settings.user_id = requested_user.user_id
	`, userID).Scan(&settings.Enabled, &lastSyncAt)
	if err != nil {
		return nil, fmt.Errorf("get health auto-sync settings: %w", err)
	}
	if lastSyncAt.Valid {
		settings.LastSyncAt = &lastSyncAt.Time
	}

	return settings, nil
}

func (r *Repository) SetAutoSyncEnabled(ctx context.Context, userID int64, enabled bool) (*AutoSyncSettings, error) {
	settings := &AutoSyncSettings{Enabled: enabled}
	var lastSyncAt pgtype.Timestamptz
	err := r.DB.QueryRow(ctx, `
		INSERT INTO health_auto_sync_settings (user_id, enabled)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO UPDATE
		SET enabled = EXCLUDED.enabled,
		    last_attempt_at = CASE
		        WHEN EXCLUDED.enabled AND NOT health_auto_sync_settings.enabled THEN NULL
		        ELSE health_auto_sync_settings.last_attempt_at
		    END,
		    updated_at = CURRENT_TIMESTAMP
		RETURNING last_success_at
	`, userID, enabled).Scan(&lastSyncAt)
	if err != nil {
		return nil, fmt.Errorf("update health auto-sync settings: %w", err)
	}
	if lastSyncAt.Valid {
		settings.LastSyncAt = &lastSyncAt.Time
	}

	return settings, nil
}

func (r *Repository) ClaimDueAutoSyncUsers(ctx context.Context) ([]int64, error) {
	rows, err := r.DB.Query(ctx, `
		WITH due_users AS (
			SELECT settings.user_id
			FROM health_auto_sync_settings settings
			JOIN health_connections connections
			  ON connections.user_id = settings.user_id
			 AND connections.provider = 'google_health'
			WHERE settings.enabled
			  AND (
			      settings.last_attempt_at IS NULL
			      OR settings.last_attempt_at <= CURRENT_TIMESTAMP - INTERVAL '30 minutes'
			  )
			ORDER BY settings.last_attempt_at NULLS FIRST, settings.user_id
			LIMIT $1
			FOR UPDATE OF settings SKIP LOCKED
		)
		UPDATE health_auto_sync_settings settings
		SET last_attempt_at = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP
		FROM due_users
		WHERE settings.user_id = due_users.user_id
		RETURNING settings.user_id
	`, autoSyncBatchSize)
	if err != nil {
		return nil, fmt.Errorf("claim due health auto-sync users: %w", err)
	}
	defer rows.Close()

	userIDs := make([]int64, 0)
	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("scan due health auto-sync user: %w", err)
		}
		userIDs = append(userIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due health auto-sync users: %w", err)
	}

	return userIDs, nil
}

func (r *Repository) CompleteAutoSync(ctx context.Context, userID int64, succeeded bool) error {
	_, err := r.DB.Exec(ctx, `
		UPDATE health_auto_sync_settings
		SET last_success_at = CASE
		        WHEN $2 THEN CURRENT_TIMESTAMP
		        ELSE last_success_at
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $1
	`, userID, succeeded)
	if err != nil {
		return fmt.Errorf("complete health auto-sync for user %d: %w", userID, err)
	}

	return nil
}

func (r *Repository) UpsertDailyActivity(ctx context.Context, userID int64, activityDate time.Time, steps *int64, distanceMeters *float64, activeEnergyKcal *float64, totalCaloriesKcal *float64, activeMinutes *float64) error {
	_, err := r.DB.Exec(ctx, `CALL health_daily_activity_upsert($1, $2, $3, $4, $5, $6, $7)`, userID, activityDate, steps, distanceMeters, activeEnergyKcal, totalCaloriesKcal, activeMinutes)
	return err
}

func (r *Repository) UpsertDailyVitals(ctx context.Context, userID int64, vitalDate time.Time, restingHeartRateBPM *float64, hrvMS *float64, zone1Minutes *float64, zone2Minutes *float64, zone3Minutes *float64, zone4Minutes *float64, zone5Minutes *float64) error {
	_, err := r.DB.Exec(ctx, `CALL health_daily_vitals_upsert($1, $2, $3, $4, $5, $6, $7, $8, $9)`, userID, vitalDate, restingHeartRateBPM, hrvMS, zone1Minutes, zone2Minutes, zone3Minutes, zone4Minutes, zone5Minutes)
	return err
}

func (r *Repository) UpsertSleepSession(ctx context.Context, userID int64, googleDataPointID string, startTime time.Time, endTime time.Time, durationMinutes float64, sleepType string, isNap bool, isMainSleep bool, processed bool, manuallyEdited bool, stagesStatus string, externalID string, minutesInSleepPeriod float64, minutesAfterWakeUp float64, minutesToFallAsleep float64, minutesAsleep float64, minutesAwake float64) (int64, error) {
	var sleepSessionID int64

	err := r.DB.QueryRow(ctx, `SELECT health_sleep_session_upsert(
            $1, $2, $3, $4, $5, $6, $7, $8, $9,
            $10, $11, $12, $13, $14, $15, $16, $17
        )`, userID, googleDataPointID, startTime, endTime, durationMinutes, sleepType, isNap, isMainSleep, processed, manuallyEdited, stagesStatus, externalID, minutesInSleepPeriod, minutesAfterWakeUp, minutesToFallAsleep, minutesAsleep, minutesAwake).Scan(&sleepSessionID)

	if err != nil {
		return 0, fmt.Errorf("upsert sleep session: %w", err)
	}

	return sleepSessionID, nil
}

func (r *Repository) UpsertSleepStage(ctx context.Context, sleepSessionID int64, stage string, startTime time.Time, endTime time.Time, durationMinutes float64) (int64, error) {
	var sleepStageID int64

	err := r.DB.QueryRow(ctx, `SELECT health_sleep_stage_upsert($1, $2, $3, $4, $5)`, sleepSessionID, stage, startTime, endTime, durationMinutes).Scan(&sleepStageID)

	if err != nil {
		return 0, fmt.Errorf("upsert sleep stage: %w", err)
	}

	return sleepStageID, nil
}

func (repo *Repository) GetDailyActivity(ctx context.Context, userID int64, dateFrom time.Time, dateTo time.Time) ([]DailyActivity, error) {
	query := `
        SELECT
            activity_date,
            steps,
            distance_meters,
            active_energy_kcal,
            total_calories_kcal,
            active_minutes
        FROM get_daily_activity($1, $2, $3)
    `

	rows, err := repo.DB.Query(ctx, query, userID, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	activities := make([]DailyActivity, 0)

	for rows.Next() {
		var activity DailyActivity

		err := rows.Scan(&activity.ActivityDate, &activity.Steps, &activity.DistanceMeters, &activity.ActiveEnergyKcal, &activity.TotalCaloriesKcal, &activity.ActiveMinutes)
		if err != nil {
			return nil, err
		}

		activities = append(activities, activity)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return activities, nil
}

func (repo *Repository) GetDailyVitals(ctx context.Context, userID int64, dateFrom time.Time, dateTo time.Time) ([]DailyVitals, error) {
	query := `
		SELECT
			vital_date,
			resting_heart_rate_bpm,
			hrv_ms,
			heart_rate_zone_1_minutes,
			heart_rate_zone_2_minutes,
			heart_rate_zone_3_minutes,
			heart_rate_zone_4_minutes,
			heart_rate_zone_5_minutes
		FROM get_daily_vitals($1, $2, $3)
	`

	rows, err := repo.DB.Query(ctx, query, userID, dateFrom, dateTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vitals := make([]DailyVitals, 0)

	for rows.Next() {
		var vital DailyVitals
		if err := rows.Scan(
			&vital.VitalDate,
			&vital.RestingHeartRateBPM,
			&vital.HRVMS,
			&vital.HeartRateZone1Minutes,
			&vital.HeartRateZone2Minutes,
			&vital.HeartRateZone3Minutes,
			&vital.HeartRateZone4Minutes,
			&vital.HeartRateZone5Minutes,
		); err != nil {
			return nil, err
		}

		vitals = append(vitals, vital)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return vitals, nil
}

func (repo *Repository) GetDailySleep(ctx context.Context, userID int64, sleepDate time.Time) ([]DailySleepSession, error) {

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}

	// Construct the requested date's IST boundaries.
	startOfDay := time.Date(sleepDate.Year(), sleepDate.Month(), sleepDate.Day(), 0, 0, 0, 0, loc)

	endOfDay := startOfDay.AddDate(0, 0, 1)

	// Convert IST boundaries to UTC because timestamps are stored in UTC.
	startUTC := startOfDay.UTC()
	endUTC := endOfDay.UTC()

	query := `
		SELECT *
		FROM get_daily_sleep($1, $2, $3)
	`

	rows, err := repo.DB.Query(ctx, query, userID, startUTC, endUTC)
	if err != nil {
		return nil, fmt.Errorf("query daily sleep: %w", err)
	}
	defer rows.Close()

	sessions := make([]DailySleepSession, 0)

	for rows.Next() {
		var session DailySleepSession
		var stagesJSON []byte

		err := rows.Scan(&session.SleepSessionID, &session.GoogleDataPointID, &session.StartTime, &session.EndTime, &session.DurationMinutes, &session.SleepType, &session.IsNap, &session.IsMainSleep, &session.Processed, &session.ManuallyEdited, &session.StagesStatus, &session.MinutesInSleepPeriod, &session.MinutesAfterWakeUp, &session.MinutesToFallAsleep, &session.MinutesAsleep, &session.MinutesAwake, &stagesJSON)
		if err != nil {
			return nil, fmt.Errorf("scan daily sleep session: %w", err)
		}

		if err := json.Unmarshal(stagesJSON, &session.Stages); err != nil {
			return nil, fmt.Errorf("unmarshal sleep stages for session %d: %w", session.SleepSessionID, err)
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily sleep sessions: %w", err)
	}

	return sessions, nil
}

func (repo *Repository) GetSleepHistory(ctx context.Context, userID int64, fromDate time.Time, toDate time.Time) ([]SleepHistorySession, error) {

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}

	startOfRange := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, loc)

	// Include the entire 'to' date.
	endOfRange := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1)

	startUTC := startOfRange.UTC()
	endUTC := endOfRange.UTC()

	query := `
		SELECT
			sleep_session_id,
			start_time,
			end_time,
			duration_minutes,
			sleep_type,
			is_nap,
			is_main_sleep,
			minutes_in_sleep_period,
			minutes_after_wake_up,
			minutes_to_fall_asleep,
			minutes_asleep,
			minutes_awake
		FROM get_daily_sleep($1, $2, $3)
		ORDER BY start_time DESC
	`

	rows, err := repo.DB.Query(ctx, query, userID, startUTC, endUTC)
	if err != nil {
		return nil, fmt.Errorf("query sleep history: %w", err)
	}
	defer rows.Close()

	sessions := make([]SleepHistorySession, 0)

	for rows.Next() {
		var session SleepHistorySession

		err := rows.Scan(&session.SleepSessionID, &session.StartTime, &session.EndTime, &session.DurationMinutes, &session.SleepType, &session.IsNap, &session.IsMainSleep, &session.MinutesInSleepPeriod, &session.MinutesAfterWakeUp, &session.MinutesToFallAsleep, &session.MinutesAsleep, &session.MinutesAwake)
		if err != nil {
			return nil, fmt.Errorf("scan sleep history session: %w", err)
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sleep history: %w", err)
	}

	return sessions, nil
}

func (repo *Repository) GetSleepSessionsByDateRange(ctx context.Context, userID int64, fromDate time.Time, toDate time.Time) ([]DailySleepSession, error) {

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return nil, fmt.Errorf("failed to load timezone: %w", err)
	}

	if fromDate.After(toDate) {
		return nil, fmt.Errorf("from date cannot be after to date")
	}

	// Convert requested IST dates into UTC boundaries.
	startOfRange := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, loc)

	endOfRange := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, 1)

	startUTC := startOfRange.UTC()
	endUTC := endOfRange.UTC()

	query := `
        SELECT *
        FROM get_daily_sleep($1, $2, $3)
    `

	rows, err := repo.DB.Query(ctx, query, userID, startUTC, endUTC)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sleep sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]DailySleepSession, 0)

	for rows.Next() {
		var session DailySleepSession
		var stagesJSON []byte

		err := rows.Scan(&session.SleepSessionID, &session.GoogleDataPointID, &session.StartTime, &session.EndTime, &session.DurationMinutes, &session.SleepType, &session.IsNap, &session.IsMainSleep, &session.Processed, &session.ManuallyEdited, &session.StagesStatus, &session.MinutesInSleepPeriod, &session.MinutesAfterWakeUp, &session.MinutesToFallAsleep, &session.MinutesAsleep, &session.MinutesAwake, &stagesJSON)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sleep session: %w", err)
		}

		if err := json.Unmarshal(stagesJSON, &session.Stages); err != nil {
			return nil, fmt.Errorf("failed to unmarshal sleep stages: %w", err)
		}

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating sleep sessions: %w", err)
	}

	return sessions, nil
}
