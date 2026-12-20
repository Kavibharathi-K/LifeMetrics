CREATE OR REPLACE FUNCTION get_daily_sleep(
    p_user_id BIGINT,
    p_start_utc TIMESTAMP,
    p_end_utc TIMESTAMP
)
RETURNS TABLE (
    sleep_session_id BIGINT,
    google_data_point_id TEXT,
    start_time TIMESTAMP,
    end_time TIMESTAMP,
    duration_minutes DOUBLE PRECISION,
    sleep_type TEXT,
    is_nap BOOLEAN,
    is_main_sleep BOOLEAN,
    processed BOOLEAN,
    manually_edited BOOLEAN,
    stages_status TEXT,
    minutes_in_sleep_period DOUBLE PRECISION,
    minutes_after_wake_up DOUBLE PRECISION,
    minutes_to_fall_asleep DOUBLE PRECISION,
    minutes_asleep DOUBLE PRECISION,
    minutes_awake DOUBLE PRECISION,
    stages JSONB
)
LANGUAGE SQL
AS $$
    SELECT
        s.id,
        s.google_data_point_id,
        s.start_time,
        s.end_time,
        s.duration_minutes,
        s.sleep_type,
        s.is_nap,
        s.is_main_sleep,
        s.processed,
        s.manually_edited,
        s.stages_status,
        s.minutes_in_sleep_period,
        s.minutes_after_wake_up,
        s.minutes_to_fall_asleep,
        s.minutes_asleep,
        s.minutes_awake,
        COALESCE(
            (
                SELECT jsonb_agg(
                    jsonb_build_object(
                        'id', st.id,
                        'stage', st.stage,
                        'start_time', st.start_time,
                        'end_time', st.end_time,
                        'duration_minutes', st.duration_minutes
                    )
                    ORDER BY st.start_time
                )
                FROM health_sleep_stages st
                WHERE st.sleep_session_id = s.id
            ),
            '[]'::JSONB
        ) AS stages
    FROM health_sleep_sessions s
    WHERE s.user_id = p_user_id
      AND s.start_time >= p_start_utc
      AND s.start_time < p_end_utc
      AND COALESCE(s.is_nap, FALSE) = FALSE
      AND COALESCE(s.is_main_sleep, FALSE) = TRUE
    ORDER BY s.start_time;
$$;
