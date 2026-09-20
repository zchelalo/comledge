DROP INDEX IF EXISTS users_name_trgm_idx;

ALTER TABLE users
  DROP COLUMN IF EXISTS second_last_name,
  DROP COLUMN IF EXISTS first_last_name,
  DROP COLUMN IF EXISTS second_name,
  DROP COLUMN IF EXISTS first_name;
