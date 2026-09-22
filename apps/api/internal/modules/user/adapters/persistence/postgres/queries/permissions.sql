-- name: GetPermissionByID :one
SELECT id, key, description, created_at, updated_at
FROM permissions
WHERE id = $1;

-- name: GetPermissionByKey :one
SELECT id, key, description, created_at, updated_at
FROM permissions
WHERE key = $1;

-- name: ListPermissions :many
SELECT id, key, description, created_at, updated_at
FROM permissions
WHERE (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL OR description ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListPermissionsPrevious :many
SELECT id, key, description, created_at, updated_at
FROM permissions
WHERE id > sqlc.arg(cursor_id)::uuid
  AND (sqlc.narg(search)::text IS NULL OR description ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;
