-- name: CreateArticleExternalLink :exec
INSERT INTO article_external_links (id, article_id, label, url, created_by, created_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetArticleExternalLinkByIDForUpdate :one
SELECT id, article_id, label, url, created_by, created_at, deleted_at
FROM article_external_links
WHERE id = $1
FOR UPDATE;

-- name: ListArticleExternalLinks :many
SELECT id, article_id, label, url, created_by, created_at, deleted_at
FROM article_external_links
WHERE article_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: UpdateArticleExternalLink :execrows
UPDATE article_external_links
SET deleted_at = $2
WHERE id = $1;
