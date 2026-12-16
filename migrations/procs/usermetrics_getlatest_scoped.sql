DROP FUNCTION IF EXISTS usermetrics_getlatest(BIGINT);

CREATE FUNCTION usermetrics_getlatest(
    p_user_id BIGINT
)
RETURNS TABLE (
    id INT,
    user_id BIGINT,
    age INT,
    gender TEXT,
    height_cm NUMERIC,
    weight_kg NUMERIC,
    activity_level TEXT,
    maintenance_calories INT,
    protein_goal INT,
    carb_goal INT,
    fat_goal INT,
    fiber_goal INT,
    created_at TIMESTAMP
)
LANGUAGE sql
AS $$
    SELECT
        um.id,
        um.user_id,
        um.age,
        um.gender,
        um.height_cm,
        um.weight_kg,
        um.activity_level,
        um.maintenance_calories,
        um.protein_goal,
        um.carb_goal,
        um.fat_goal,
        um.fiber_goal,
        um.created_at
    FROM user_metrics um
    WHERE um.user_id = p_user_id
    ORDER BY um.created_at DESC, um.id DESC
    LIMIT 1;
$$;
