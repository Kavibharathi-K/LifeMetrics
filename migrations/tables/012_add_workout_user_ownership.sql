BEGIN;

-- ============================================================
-- Add user ownership to workout schedules
-- ============================================================

ALTER TABLE workout_schedules
ADD COLUMN user_id BIGINT;


-- ============================================================
-- Assign existing workout schedules to the current user
-- ============================================================

DO $$
DECLARE
    oldest_user_id BIGINT;
BEGIN
    IF EXISTS (
        SELECT 1
        FROM workout_schedules
        WHERE user_id IS NULL
    ) THEN
        SELECT id
        INTO oldest_user_id
        FROM users
        ORDER BY created_at, id
        LIMIT 1;

        IF oldest_user_id IS NULL THEN
            RAISE EXCEPTION
                'Cannot assign legacy workout schedules: no registered users exist';
        END IF;

        UPDATE workout_schedules
        SET user_id = oldest_user_id
        WHERE user_id IS NULL;
    END IF;
END;
$$;


-- ============================================================
-- user_id is required
-- ============================================================

ALTER TABLE workout_schedules
ALTER COLUMN user_id SET NOT NULL;


-- ============================================================
-- Foreign key to users
-- ============================================================

ALTER TABLE workout_schedules
ADD CONSTRAINT fk_workout_schedules_user
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE;


-- ============================================================
-- Remove global day uniqueness
-- ============================================================

ALTER TABLE workout_schedules
DROP CONSTRAINT IF EXISTS unique_workout_schedule_day;


-- ============================================================
-- One workout per day per user
-- ============================================================

ALTER TABLE workout_schedules
ADD CONSTRAINT unique_user_workout_schedule_day
UNIQUE (user_id, day_of_week);


COMMIT;