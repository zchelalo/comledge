-- name: CreateRole :exec
INSERT INTO roles (id, key, name, description, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetRoleByID :one
SELECT id, key, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetRoleByKey :one
SELECT id, key, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE key = $1
  AND deleted_at IS NULL;

-- name: GetRoleByIDForUpdate :one
SELECT id, key, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: ListRoles :many
SELECT id, key, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE deleted_at IS NULL
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListRolesPrevious :many
SELECT id, key, name, description, created_at, updated_at, deleted_at
FROM roles
WHERE deleted_at IS NULL
  AND id > sqlc.arg(cursor_id)::uuid
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: UpdateRole :execrows
UPDATE roles
SET key = $2,
    name = $3,
    description = $4,
    updated_at = $5,
    deleted_at = $6
WHERE id = $1;
