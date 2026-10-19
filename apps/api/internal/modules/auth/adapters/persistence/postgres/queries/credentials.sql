-- name: CreateAccount :exec
INSERT INTO users (id, email, password_hash, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: GetAccountByEmail :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at,
       first_name, second_name, first_last_name, second_last_name,
       credential_version
FROM users
WHERE email = $1
  AND deleted_at IS NULL;

-- name: GetAccountByID :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at,
       first_name, second_name, first_last_name, second_last_name,
       credential_version
FROM users
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetAccountByEmailForUpdate :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at,
       first_name, second_name, first_last_name, second_last_name,
       credential_version
FROM users
WHERE email = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: GetAccountByIDForUpdate :one
SELECT id, email, password_hash, created_at, updated_at, deleted_at,
       first_name, second_name, first_last_name, second_last_name,
       credential_version
FROM users
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: UpdateAccountPassword :execrows
UPDATE users
SET password_hash = $2,
    credential_version = credential_version + 1,
    updated_at = $3
WHERE id = $1
  AND deleted_at IS NULL;
