ALTER TABLE users
  ADD COLUMN first_name varchar(100),
  ADD COLUMN second_name varchar(100),
  ADD COLUMN first_last_name varchar(100),
  ADD COLUMN second_last_name varchar(100);

CREATE INDEX users_name_trgm_idx
  ON users USING GIN ((
    lower(BTRIM(
      COALESCE(NULLIF(BTRIM(first_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(first_last_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_last_name), ''), '')
    ))
  ) gin_trgm_ops)
  WHERE deleted_at IS NULL;
