-- name: CreateVersionLink :exec
INSERT INTO article_version_links (source_version_id, target_article_id, created_at)
VALUES ($1, $2, $3)
ON CONFLICT (source_version_id, target_article_id) DO NOTHING;

-- name: ListLinksByVersion :many
SELECT source_version_id, target_article_id, created_at
FROM article_version_links
WHERE source_version_id = $1
  AND (sqlc.narg(cursor_article_id)::uuid IS NULL OR target_article_id < sqlc.narg(cursor_article_id)::uuid)
ORDER BY target_article_id DESC
LIMIT sqlc.arg(limit_count)::int;
