BEGIN;

ALTER TABLE meals
    ADD COLUMN IF NOT EXISTS user_id BIGINT;

ALTER TABLE user_metrics
    ADD COLUMN IF NOT EXISTS user_id BIGINT,
    ADD COLUMN IF NOT EXISTS fiber_goal INT NOT NULL DEFAULT 35;

ALTER TABLE workout_email_settings
    ADD COLUMN IF NOT EXISTS user_id BIGINT;

DO $$
DECLARE
    oldest_user_id BIGINT;
    has_legacy_data BOOLEAN;
BEGIN
    SELECT id
    INTO oldest_user_id
    FROM users
    ORDER BY created_at, id
    LIMIT 1;

    SELECT
        EXISTS (SELECT 1 FROM meals WHERE user_id IS NULL)
        OR EXISTS (SELECT 1 FROM user_metrics WHERE user_id IS NULL)
        OR EXISTS (
            SELECT 1
            FROM workout_email_settings
            WHERE user_id IS NULL
              AND (email <> '' OR email_time <> '')
        )
    INTO has_legacy_data;

    IF has_legacy_data AND oldest_user_id IS NULL THEN
        RAISE EXCEPTION
            'Cannot assign legacy meal, metrics, or workout email data: no registered users exist';
    END IF;

    -- Older migration 012 assigned legacy schedules to account 4. Keep
    -- same-weekday schedules there so neither schedule is overwritten.
    IF oldest_user_id IS NOT NULL AND oldest_user_id <> 4
       AND EXISTS (
           SELECT 1
           FROM workout_schedules
           WHERE user_id = 4
       ) THEN
        UPDATE workout_schedules legacy_schedule
        SET user_id = oldest_user_id
        WHERE legacy_schedule.user_id = 4
          AND NOT EXISTS (
              SELECT 1
              FROM workout_schedules oldest_schedule
              WHERE oldest_schedule.user_id = oldest_user_id
                AND oldest_schedule.day_of_week = legacy_schedule.day_of_week
          );
    END IF;

    IF oldest_user_id IS NOT NULL THEN
        UPDATE meals
        SET user_id = oldest_user_id
        WHERE user_id IS NULL;

        UPDATE user_metrics
        SET user_id = oldest_user_id
        WHERE user_id IS NULL;

        UPDATE workout_email_settings
        SET user_id = oldest_user_id
        WHERE user_id IS NULL
          AND (email <> '' OR email_time <> '');
    END IF;

    DELETE FROM workout_email_settings
    WHERE user_id IS NULL;
END;
$$;

ALTER TABLE meals
    ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE user_metrics
    ALTER COLUMN user_id SET NOT NULL;

ALTER TABLE workout_email_settings
    DROP CONSTRAINT IF EXISTS chk_workout_email_settings_singleton,
    DROP CONSTRAINT IF EXISTS workout_email_settings_pkey,
    DROP COLUMN IF EXISTS workout_email_settings_id,
    ALTER COLUMN user_id SET NOT NULL,
    ADD CONSTRAINT workout_email_settings_pkey PRIMARY KEY (user_id);

DO $$
DECLARE
    target RECORD;
    target_table REGCLASS;
    user_id_attnum SMALLINT;
    users_id_attnum SMALLINT;
    constraint_exists BOOLEAN;
    constraint_matches BOOLEAN;
    constraint_is_desired BOOLEAN;
BEGIN
    FOR target IN
        SELECT *
        FROM (VALUES
            ('meals', 'fk_meals_user'),
            ('user_metrics', 'fk_user_metrics_user'),
            ('workout_email_settings', 'fk_workout_email_settings_user')
        ) AS constraints_to_check(table_name, constraint_name)
    LOOP
        target_table := to_regclass(target.table_name);

        SELECT attnum
        INTO user_id_attnum
        FROM pg_attribute
        WHERE attrelid = target_table
          AND attname = 'user_id'
          AND NOT attisdropped;

        SELECT attnum
        INTO users_id_attnum
        FROM pg_attribute
        WHERE attrelid = 'users'::regclass
          AND attname = 'id'
          AND NOT attisdropped;

        SELECT EXISTS (
            SELECT 1
            FROM pg_constraint
            WHERE conrelid = target_table
              AND conname = target.constraint_name
        )
        INTO constraint_exists;

        IF constraint_exists THEN
            SELECT EXISTS (
                SELECT 1
                FROM pg_constraint
                WHERE conrelid = target_table
                  AND conname = target.constraint_name
                  AND contype = 'f'
                  AND confrelid = 'users'::regclass
                  AND conkey = ARRAY[user_id_attnum]::SMALLINT[]
                  AND confkey = ARRAY[users_id_attnum]::SMALLINT[]
            )
            INTO constraint_matches;

            IF NOT constraint_matches THEN
                RAISE EXCEPTION
                    'Existing constraint % on % has an unexpected definition',
                    target.constraint_name,
                    target.table_name;
            END IF;

            SELECT EXISTS (
                SELECT 1
                FROM pg_constraint
                WHERE conrelid = target_table
                  AND conname = target.constraint_name
                  AND contype = 'f'
                  AND confrelid = 'users'::regclass
                  AND conkey = ARRAY[user_id_attnum]::SMALLINT[]
                  AND confkey = ARRAY[users_id_attnum]::SMALLINT[]
                  AND confdeltype = 'c'
                  AND confupdtype = 'a'
                  AND confmatchtype = 's'
                  AND convalidated
                  AND NOT condeferrable
            )
            INTO constraint_is_desired;

            IF NOT constraint_is_desired THEN
                EXECUTE format(
                    'ALTER TABLE %I DROP CONSTRAINT %I',
                    target.table_name,
                    target.constraint_name
                );
                EXECUTE format(
                    'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE',
                    target.table_name,
                    target.constraint_name
                );
            END IF;
        ELSE
            EXECUTE format(
                'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE',
                target.table_name,
                target.constraint_name
            );
        END IF;
    END LOOP;
END;
$$;

COMMIT;
