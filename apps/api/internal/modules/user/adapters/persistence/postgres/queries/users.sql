-- name: GetUserByID :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetUserByIDIncludingDeleted :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE id = $1;

-- name: GetUserByEmail :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE email = $1
  AND deleted_at IS NULL;

-- name: GetUserByEmailIncludingDeleted :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE email = $1
ORDER BY (deleted_at IS NULL) DESC, created_at DESC
LIMIT 1;

-- name: CountUsers :one
-- Every account counts, including soft-deleted ones, so initial provisioning can
-- tell an empty database from one whose superadmin must be recovered manually.
SELECT COUNT(*) FROM users;

-- name: CreateUser :exec
INSERT INTO users (
  id, email, password_hash, first_name, second_name, first_last_name,
  second_last_name, created_at, updated_at, deleted_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULL);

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

-- name: UpdateUserPassword :execrows
UPDATE users
SET password_hash = $2,
    credential_version = credential_version + 1,
    updated_at = $3
WHERE id = $1;

-- name: ListUsers :many
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE ((sqlc.arg(status)::text = 'active' AND deleted_at IS NULL)
    OR (sqlc.arg(status)::text = 'inactive' AND deleted_at IS NOT NULL))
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
WHERE ((sqlc.arg(status)::text = 'active' AND deleted_at IS NULL)
    OR (sqlc.arg(status)::text = 'inactive' AND deleted_at IS NOT NULL))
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

-- name: GetUserByIDForUpdateIncludingDeleted :one
SELECT id, email, first_name, second_name, first_last_name, second_last_name,
       created_at, updated_at, deleted_at
FROM users
WHERE id = $1
FOR UPDATE;
