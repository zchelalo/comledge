-- name: CreateArticleType :exec
INSERT INTO article_types (id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetArticleTypeByID :one
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetArticleTypeByKey :one
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE key = $1
  AND deleted_at IS NULL;

-- name: GetArticleTypeByIDForUpdate :one
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: UpdateArticleType :execrows
UPDATE article_types SET key=$2, name=$3, description=$4, owner_can_edit=$5, owner_can_manage_permissions=$6, requires_publication=$7, updated_at=$8, deleted_at=$9 WHERE id=$1;

-- name: CreateArticleLevel :exec
INSERT INTO article_levels (id, key, name, description, sort_order, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetArticleLevelByID :one
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetArticleLevelByKey :one
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE key = $1
  AND deleted_at IS NULL;

-- name: GetArticleLevelByIDForUpdate :one
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: UpdateArticleLevel :execrows
UPDATE article_levels SET key=$2, name=$3, description=$4, sort_order=$5, updated_at=$6, deleted_at=$7 WHERE id=$1;

-- name: ActiveArticleTypeIDs :many
SELECT id FROM article_types WHERE deleted_at IS NULL;

-- name: ActiveArticleLevelIDs :many
SELECT id FROM article_levels WHERE deleted_at IS NULL;

-- name: ListArticleTypes :many
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE deleted_at IS NULL
  AND (sqlc.narg(ids)::uuid[] IS NULL OR id = ANY(sqlc.narg(ids)::uuid[]))
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR key ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticleTypesPrevious :many
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE deleted_at IS NULL
  AND (sqlc.narg(ids)::uuid[] IS NULL OR id = ANY(sqlc.narg(ids)::uuid[]))
  AND id > sqlc.arg(cursor_id)::uuid
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR key ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticleLevels :many
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE deleted_at IS NULL
  AND (sqlc.narg(ids)::uuid[] IS NULL OR id = ANY(sqlc.narg(ids)::uuid[]))
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR key ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticleLevelsPrevious :many
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE deleted_at IS NULL
  AND (sqlc.narg(ids)::uuid[] IS NULL OR id = ANY(sqlc.narg(ids)::uuid[]))
  AND id > sqlc.arg(cursor_id)::uuid
  AND (
    sqlc.narg(search)::text IS NULL
    OR name ILIKE '%' || sqlc.narg(search)::text || '%'
    OR key ILIKE '%' || sqlc.narg(search)::text || '%'
    OR description ILIKE '%' || sqlc.narg(search)::text || '%'
  )
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;
