DROP PROCEDURE IF EXISTS add_meal_item(BIGINT, TEXT, DATE, TEXT, NUMERIC);

CREATE OR REPLACE PROCEDURE add_meal_item(
    p_user_id BIGINT,
    p_meal_type TEXT,
    p_meal_date DATE,
    p_food_name TEXT,
    p_quantity NUMERIC,
    p_measurement_type TEXT
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_meal_id INT;
    v_food_id INT;
    v_existing_item_id INT;
    v_base_quantity NUMERIC;
    v_food_measurement_type VARCHAR(20);
    v_calories NUMERIC;
    v_protein NUMERIC;
    v_carbs NUMERIC;
    v_fat NUMERIC;
    v_fiber NUMERIC;
    v_factor NUMERIC;
    v_item_calories NUMERIC;
    v_item_protein NUMERIC;
    v_item_carbs NUMERIC;
    v_item_fat NUMERIC;
    v_item_fiber NUMERIC;
BEGIN
    IF p_quantity <= 0 THEN
        RAISE EXCEPTION USING ERRCODE = '22023', MESSAGE = 'quantity must be greater than zero';
    END IF;

    SELECT
        food_id,
        measurement_type,
        base_quantity,
        calories,
        protein,
        carbs,
        fat,
        fiber
    INTO
        v_food_id,
        v_food_measurement_type,
        v_base_quantity,
        v_calories,
        v_protein,
        v_carbs,
        v_fat,
        v_fiber
    FROM foods
    WHERE LOWER(name) = LOWER(p_food_name);

    IF v_food_id IS NULL THEN
        RAISE EXCEPTION USING ERRCODE = '22023', MESSAGE = 'food not found';
    END IF;

    IF p_measurement_type IS NULL OR NOT (
        LOWER(v_food_measurement_type) = LOWER(p_measurement_type)
        OR (
            LOWER(v_food_measurement_type) IN ('g', 'gram', 'grams')
            AND LOWER(p_measurement_type) IN ('g', 'gram', 'grams')
        )
    ) THEN
        RAISE EXCEPTION USING ERRCODE = '22023', MESSAGE = 'measurement type does not match food base unit';
    END IF;

    IF v_base_quantity <= 0 THEN
        RAISE EXCEPTION USING ERRCODE = '22023', MESSAGE = 'food base quantity must be greater than zero';
    END IF;

    v_factor := p_quantity / v_base_quantity;
    v_item_calories := v_calories * v_factor;
    v_item_protein := v_protein * v_factor;
    v_item_carbs := v_carbs * v_factor;
    v_item_fat := v_fat * v_factor;
    v_item_fiber := v_fiber * v_factor;

    SELECT meal_id
    INTO v_meal_id
    FROM meals
    WHERE user_id = p_user_id
      AND meal_type = p_meal_type
      AND meal_date = p_meal_date;

    IF v_meal_id IS NULL THEN
        INSERT INTO meals (
            user_id,
            meal_type,
            meal_date,
            total_calories,
            total_protein,
            total_carbs,
            total_fat,
            total_fiber
        )
        VALUES (
            p_user_id,
            p_meal_type,
            p_meal_date,
            0,
            0,
            0,
            0,
            0
        )
        RETURNING meal_id INTO v_meal_id;
    END IF;

    SELECT meal_item_id
    INTO v_existing_item_id
    FROM meal_items
    WHERE meal_id = v_meal_id
      AND food_id = v_food_id;

    IF v_existing_item_id IS NULL THEN
        INSERT INTO meal_items (
            meal_id,
            food_id,
            quantity,
            calories,
            protein,
            carbs,
            fat,
            fiber
        )
        VALUES (
            v_meal_id,
            v_food_id,
            p_quantity,
            v_item_calories,
            v_item_protein,
            v_item_carbs,
            v_item_fat,
            v_item_fiber
        );
    ELSE
        UPDATE meal_items
        SET
            quantity = quantity + p_quantity,
            calories = calories + v_item_calories,
            protein = protein + v_item_protein,
            carbs = carbs + v_item_carbs,
            fat = fat + v_item_fat,
            fiber = fiber + v_item_fiber
        WHERE meal_item_id = v_existing_item_id;
    END IF;

    UPDATE meals
    SET
        total_calories = total_calories + v_item_calories,
        total_protein = total_protein + v_item_protein,
        total_carbs = total_carbs + v_item_carbs,
        total_fat = total_fat + v_item_fat,
        total_fiber = total_fiber + v_item_fiber
    WHERE meal_id = v_meal_id;
END;
$$;
