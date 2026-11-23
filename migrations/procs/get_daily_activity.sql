CREATE OR REPLACE FUNCTION get_daily_activity(
    p_user_id BIGINT,
    p_date_from DATE,
    p_date_to DATE
)
RETURNS TABLE (
    activity_date DATE,
    steps BIGINT,
    distance_meters DOUBLE PRECISION,
    active_energy_kcal DOUBLE PRECISION,
    total_calories_kcal DOUBLE PRECISION,
    active_minutes DOUBLE PRECISION
)
LANGUAGE SQL
AS $$
    SELECT
        hda.activity_date,
        hda.steps,
        hda.distance_meters,
        hda.active_energy_kcal,
        hda.total_calories_kcal,
        hda.active_minutes
    FROM health_daily_activity hda
    WHERE hda.user_id = p_user_id
      AND hda.activity_date BETWEEN p_date_from AND p_date_to
    ORDER BY hda.activity_date;
$$;