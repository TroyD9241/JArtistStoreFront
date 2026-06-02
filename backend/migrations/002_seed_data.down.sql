-- 002_seed_data.down.sql

DELETE FROM manufacturers;
DELETE FROM genres WHERE parent_id IS NOT NULL;
DELETE FROM genres;
DELETE FROM categories;