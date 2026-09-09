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
