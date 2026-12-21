BEGIN;

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Rice', 'gram', 100.00, 130.00, 2.50, 28.00, 0.30, 0.40, '2026-03-28 10:37:43.018876'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'rice');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Boiled Egg', 'unit', 1.00, 78.00, 6.30, 0.60, 5.30, 0.00, '2026-04-01 20:35:31.896019'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'boiled egg');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Dosa', 'unit', 1.00, 133.00, 3.50, 22.00, 3.50, 1.20, '2026-04-11 19:10:17.302336'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'dosa');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Protein Oats', 'gram', 100.00, 364.00, 26.00, 57.30, 6.00, 11.10, '2026-04-11 19:10:17.302336'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'protein oats');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Banana', 'unit', 1.00, 105.00, 1.30, 27.00, 0.30, 3.10, '2026-04-11 19:17:40.64447'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'banana');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Apple', 'gram', 100.00, 52.00, 0.50, 13.80, 0.20, 2.50, '2026-04-11 19:17:49.099069'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'apple');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Guava', 'unit', 1.00, 68.00, 2.60, 14.00, 1.00, 5.40, '2026-04-11 19:18:01.175517'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'guava');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Chicken', 'gram', 100.00, 165.00, 26.00, 0.00, 3.60, 0.00, '2026-04-11 19:18:09.826333'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'chicken');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Honey', 'unit', 1.00, 64.00, 0.00, 17.00, 0.00, 0.00, '2026-04-11 19:18:26.340637'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'honey');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Peanuts', 'gram', 100.00, 567.00, 25.80, 16.10, 49.20, 8.50, '2026-04-11 19:22:46.291449'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'peanuts');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Curd', 'gram', 100.00, 61.00, 3.50, 4.70, 3.30, 0.00, '2026-04-11 19:22:55.017959'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'curd');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Green Peas', 'gram', 100.00, 81.00, 5.40, 14.00, 0.40, 5.10, '2026-04-11 19:23:02.486518'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'green peas');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Mixed Vegetables', 'gram', 100.00, 65.00, 2.50, 13.00, 0.50, 4.00, '2026-04-11 19:23:09.566714'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'mixed vegetables');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Sweet Potato', 'gram', 100.00, 86.00, 1.60, 20.10, 0.10, 3.00, '2026-04-11 19:23:17.495683'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'sweet potato');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Idli', 'unit', 1.00, 58.00, 2.00, 12.00, 0.40, 0.80, '2026-04-11 19:24:55.008458'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'idli');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Chapati', 'unit', 1.00, 120.00, 3.00, 20.00, 3.00, 2.50, '2026-04-11 19:25:28.271288'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'chapati');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Paneer', 'gram', 100.00, 265.00, 18.00, 1.20, 20.00, 0.00, '2026-04-11 19:25:51.708198'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'paneer');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Milk', 'gram', 100.00, 60.00, 3.20, 5.00, 3.30, 0.00, '2026-04-11 19:26:13.956153'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'milk');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Moong Dal', 'gram', 100.00, 347.00, 24.00, 63.00, 1.20, 16.00, '2026-04-11 19:26:32.544693'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'moong dal');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Channa', 'gram', 100.00, 364.00, 19.00, 61.00, 6.00, 17.00, '2026-04-11 19:26:41.247244'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'channa');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Fish', 'gram', 100.00, 150.00, 22.00, 0.00, 7.00, 0.00, '2026-04-12 15:21:21.80087'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'fish');

INSERT INTO foods (name, measurement_type, base_quantity, calories, protein, carbs, fat, fiber, created_at)
SELECT 'Pomegranate', 'gram', 100.00, 83.00, 1.70, 18.70, 1.20, 4.00, '2026-06-05 18:24:20.208545'
WHERE NOT EXISTS (SELECT 1 FROM foods WHERE LOWER(TRIM(name)) = 'pomegranate');

SELECT setval(
    pg_get_serial_sequence('foods', 'food_id'),
    GREATEST(COALESCE(MAX(food_id), 1), 1),
    true
) FROM foods;

COMMIT;
