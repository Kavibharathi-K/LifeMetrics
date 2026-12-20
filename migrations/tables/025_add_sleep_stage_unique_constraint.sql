BEGIN;

DELETE FROM health_sleep_stages duplicate_stage
USING (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY sleep_session_id, start_time, end_time
            ORDER BY id
        ) AS duplicate_number
    FROM health_sleep_stages
) ranked_duplicate
WHERE duplicate_stage.id = ranked_duplicate.id
  AND ranked_duplicate.duplicate_number > 1;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'health_sleep_stages_session_time_unique'
          AND conrelid = 'health_sleep_stages'::regclass
    ) THEN
        ALTER TABLE health_sleep_stages
            ADD CONSTRAINT health_sleep_stages_session_time_unique
            UNIQUE (sleep_session_id, start_time, end_time);
    END IF;
END;
$$;

COMMIT;
