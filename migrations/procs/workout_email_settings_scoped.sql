DROP FUNCTION IF EXISTS get_workout_email_settings(INT);
DROP FUNCTION IF EXISTS update_workout_email_settings(INT, VARCHAR, VARCHAR);
DROP FUNCTION IF EXISTS get_workout_email_users();

CREATE FUNCTION get_workout_email_settings(
    p_user_id BIGINT
)
RETURNS TABLE (
    email VARCHAR(254),
    email_time VARCHAR(5),
    updated_at TIMESTAMP
)
LANGUAGE sql
AS $$
    SELECT
        wes.email,
        wes.email_time,
        wes.updated_at
    FROM workout_email_settings wes
    WHERE wes.user_id = p_user_id;
$$;

CREATE FUNCTION update_workout_email_settings(
    p_user_id BIGINT,
    p_email VARCHAR(254),
    p_email_time VARCHAR(5)
)
RETURNS TIMESTAMP
LANGUAGE plpgsql
AS $$
DECLARE
    v_updated_at TIMESTAMP;
BEGIN
    INSERT INTO workout_email_settings (
        user_id,
        email,
        email_time
    )
    VALUES (
        p_user_id,
        p_email,
        p_email_time
    )
    ON CONFLICT (user_id)
    DO UPDATE SET
        email = EXCLUDED.email,
        email_time = EXCLUDED.email_time,
        updated_at = CURRENT_TIMESTAMP
    RETURNING updated_at INTO v_updated_at;

    RETURN v_updated_at;
END;
$$;

CREATE FUNCTION get_workout_email_users()
RETURNS TABLE (
    user_id BIGINT
)
LANGUAGE sql
AS $$
    SELECT wes.user_id
    FROM workout_email_settings wes
    WHERE wes.email <> ''
      AND wes.email_time <> '';
$$;
