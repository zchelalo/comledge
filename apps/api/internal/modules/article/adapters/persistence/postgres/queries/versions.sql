-- name: CreateVersion :exec
INSERT INTO article_versions (id, article_id, version_number, title, content_json, content_text, status, created_by, last_updated_by, created_at, updated_at, published_at, archived_at, revision)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetVersionByID :one
SELECT id, article_id, version_number, title, content_json, content_text, status, created_by, last_updated_by, created_at, updated_at, published_at, archived_at, revision
FROM article_versions
WHERE id = $1;

-- name: GetVersionByIDForUpdate :one
SELECT id, article_id, version_number, title, content_json, content_text, status, created_by, last_updated_by, created_at, updated_at, published_at, archived_at, revision
FROM article_versions
WHERE id = $1
FOR UPDATE;

-- name: ListVersionsByArticle :many
SELECT id, article_id, version_number, title, content_json, content_text, status, created_by, last_updated_by, created_at, updated_at, published_at, archived_at, revision
FROM article_versions
WHERE article_id = $1
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
  AND (sqlc.narg(search)::text IS NULL OR title ILIKE '%' || sqlc.narg(search)::text || '%' OR content_text ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: NextVersionNumber :one
SELECT COALESCE(MAX(version_number), 0) + 1
FROM article_versions
WHERE article_id = $1;

-- name: UpdateVersion :execrows
UPDATE article_versions
SET title = $2,
    content_json = $3,
    content_text = $4,
    status = $5,
    last_updated_by = $6,
    updated_at = $7,
    published_at = $8,
    archived_at = $9,
    revision = $10
WHERE id = $1;
