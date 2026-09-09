-- name: GetArticleTypeByID :one
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE id = $1
  AND deleted_at IS NULL;

-- name: GetArticleLevelByID :one
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListArticleTypes :many
SELECT id, key, name, description, owner_can_edit, owner_can_manage_permissions, requires_publication, created_at, updated_at, deleted_at
FROM article_types
WHERE deleted_at IS NULL
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL OR name ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticleLevels :many
SELECT id, key, name, description, sort_order, created_at, updated_at, deleted_at
FROM article_levels
WHERE deleted_at IS NULL
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;
