-- name: GetUserByID :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE email = $1
  AND deleted_at IS NULL;

-- name: UpdateUser :execrows
UPDATE users
SET email = $2,
    first_name = $3,
    second_name = $4,
    first_last_name = $5,
    second_last_name = $6,
    updated_at = $7,
    deleted_at = $8
WHERE id = $1;

-- name: ListUsers :many
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
  AND (sqlc.narg(search)::text IS NULL
    OR email ILIKE '%' || sqlc.narg(search)::text || '%'
    OR lower(BTRIM(
      COALESCE(NULLIF(BTRIM(first_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(first_last_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_last_name), ''), '')
    )) LIKE '%' || lower(sqlc.narg(search)::text) || '%')
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListUsersPrevious :many
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
  AND id > sqlc.arg(cursor_id)::uuid
  AND (sqlc.narg(search)::text IS NULL
    OR email ILIKE '%' || sqlc.narg(search)::text || '%'
    OR lower(BTRIM(
      COALESCE(NULLIF(BTRIM(first_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(first_last_name), '') || ' ', '') ||
      COALESCE(NULLIF(BTRIM(second_last_name), ''), '')
    )) LIKE '%' || lower(sqlc.narg(search)::text) || '%')
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: GetUserByIDForUpdate :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;
