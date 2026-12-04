
CREATE OR REPLACE FUNCTION get_daily_vitals(
    p_user_id BIGINT,
    p_date_from DATE,
    p_date_to DATE
)
RETURNS TABLE (
    vital_date DATE,
    resting_heart_rate_bpm DOUBLE PRECISION,
    hrv_ms DOUBLE PRECISION,
    heart_rate_zone_1_minutes DOUBLE PRECISION,
    heart_rate_zone_2_minutes DOUBLE PRECISION,
    heart_rate_zone_3_minutes DOUBLE PRECISION,
    heart_rate_zone_4_minutes DOUBLE PRECISION,
    heart_rate_zone_5_minutes DOUBLE PRECISION
)
LANGUAGE SQL
AS $$
    SELECT
        hdv.vital_date,
        hdv.resting_heart_rate_bpm,
        hdv.hrv_ms,
        hdv.heart_rate_zone_1_minutes,
        hdv.heart_rate_zone_2_minutes,
        hdv.heart_rate_zone_3_minutes,
        hdv.heart_rate_zone_4_minutes,
        hdv.heart_rate_zone_5_minutes
    FROM health_daily_vitals hdv
    WHERE hdv.user_id = p_user_id
      AND hdv.vital_date BETWEEN p_date_from AND p_date_to
    ORDER BY hdv.vital_date;
$$;
