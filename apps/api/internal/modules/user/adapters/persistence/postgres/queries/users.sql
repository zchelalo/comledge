-- name: GetUserByID :one
SELECT id, email, created_at, updated_at, deleted_at
FROM users
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetUserByEmail :one
SELECT id, email, created_at, updated_at, deleted_at
FROM users
WHERE email = $1
  AND deleted_at IS NULL;

-- name: UpdateUser :execrows
UPDATE users
SET email = $2,
    updated_at = $3,
    deleted_at = $4
WHERE id = $1;

-- name: ListUsers :many
SELECT id, email, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
  AND (sqlc.narg(search)::text IS NULL OR email ILIKE '%' || sqlc.narg(search)::text || '%')
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListUsersPrevious :many
SELECT id, email, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
  AND id > sqlc.arg(cursor_id)::uuid
  AND (sqlc.narg(search)::text IS NULL OR email ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: GetUserByIDForUpdate :one
SELECT id, email, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
FOR UPDATE;
