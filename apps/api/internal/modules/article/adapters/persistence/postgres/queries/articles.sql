-- name: CreateArticle :exec
INSERT INTO articles (id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetArticleByID :one
SELECT id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at
FROM articles
WHERE id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL;

-- name: GetArticleByIDForUpdate :one
SELECT id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at
FROM articles
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: ListArticles :many
SELECT a.id, a.slug, a.article_type_id, a.article_level_id, a.section_id, a.created_by, a.owner_id, a.published_version_id, a.draft_version_id, a.sort_order, a.created_at, a.updated_at, a.archived_at, a.deleted_at,
       COALESCE(v.title, '') AS title
FROM articles a
JOIN article_types t ON t.id = a.article_type_id AND t.deleted_at IS NULL
LEFT JOIN article_versions v ON v.id = CASE
  WHEN sqlc.arg(collection)::text = 'continue' THEN a.draft_version_id
  WHEN NOT t.requires_publication AND a.draft_version_id IS NOT NULL THEN a.draft_version_id
  ELSE COALESCE(a.published_version_id, a.draft_version_id)
END AND v.article_id = a.id
WHERE a.deleted_at IS NULL
  AND a.archived_at IS NULL
  AND (sqlc.narg(section_id)::uuid IS NULL OR a.section_id = sqlc.narg(section_id)::uuid)
  AND (sqlc.narg(article_type_id)::uuid IS NULL OR a.article_type_id = sqlc.narg(article_type_id)::uuid)
  AND (sqlc.narg(article_level_id)::uuid IS NULL OR a.article_level_id = sqlc.narg(article_level_id)::uuid)
  AND (sqlc.narg(owner_id)::uuid IS NULL OR a.owner_id = sqlc.narg(owner_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'owned' OR a.owner_id = sqlc.arg(actor_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'continue' OR a.draft_version_id IS NOT NULL)
  AND (sqlc.arg(collection)::text <> 'contributed' OR EXISTS (
    SELECT 1 FROM article_contributors ac
    WHERE ac.article_id = a.id AND ac.user_id = sqlc.arg(actor_id)::uuid
  ))
  AND (sqlc.narg(cursor_id)::uuid IS NULL
    OR (sqlc.arg(collection)::text = 'continue'
      AND (a.updated_at, a.id) < (sqlc.narg(cursor_updated_at)::timestamptz, sqlc.narg(cursor_id)::uuid))
    OR (sqlc.arg(collection)::text <> 'continue' AND a.id < sqlc.narg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL
    OR COALESCE(v.title, '') ILIKE '%' || sqlc.narg(search)::text || '%'
    OR (sqlc.arg(in_content)::bool AND COALESCE(v.content_text, '') ILIKE '%' || sqlc.narg(search)::text || '%'))
ORDER BY CASE WHEN sqlc.arg(collection)::text = 'continue' THEN a.updated_at END DESC,
         a.id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticlesPrevious :many
SELECT a.id, a.slug, a.article_type_id, a.article_level_id, a.section_id, a.created_by, a.owner_id, a.published_version_id, a.draft_version_id, a.sort_order, a.created_at, a.updated_at, a.archived_at, a.deleted_at,
       COALESCE(v.title, '') AS title
FROM articles a
JOIN article_types t ON t.id = a.article_type_id AND t.deleted_at IS NULL
LEFT JOIN article_versions v ON v.id = CASE
  WHEN sqlc.arg(collection)::text = 'continue' THEN a.draft_version_id
  WHEN NOT t.requires_publication AND a.draft_version_id IS NOT NULL THEN a.draft_version_id
  ELSE COALESCE(a.published_version_id, a.draft_version_id)
END AND v.article_id = a.id
WHERE a.deleted_at IS NULL
  AND a.archived_at IS NULL
  AND (sqlc.narg(section_id)::uuid IS NULL OR a.section_id = sqlc.narg(section_id)::uuid)
  AND (sqlc.narg(article_type_id)::uuid IS NULL OR a.article_type_id = sqlc.narg(article_type_id)::uuid)
  AND (sqlc.narg(article_level_id)::uuid IS NULL OR a.article_level_id = sqlc.narg(article_level_id)::uuid)
  AND (sqlc.narg(owner_id)::uuid IS NULL OR a.owner_id = sqlc.narg(owner_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'owned' OR a.owner_id = sqlc.arg(actor_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'continue' OR a.draft_version_id IS NOT NULL)
  AND (sqlc.arg(collection)::text <> 'contributed' OR EXISTS (
    SELECT 1 FROM article_contributors ac
    WHERE ac.article_id = a.id AND ac.user_id = sqlc.arg(actor_id)::uuid
  ))
  AND ((sqlc.arg(collection)::text = 'continue'
      AND (a.updated_at, a.id) > (sqlc.narg(cursor_updated_at)::timestamptz, sqlc.arg(cursor_id)::uuid))
    OR (sqlc.arg(collection)::text <> 'continue' AND a.id > sqlc.arg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL
    OR COALESCE(v.title, '') ILIKE '%' || sqlc.narg(search)::text || '%'
    OR (sqlc.arg(in_content)::bool AND COALESCE(v.content_text, '') ILIKE '%' || sqlc.narg(search)::text || '%'))
ORDER BY CASE WHEN sqlc.arg(collection)::text = 'continue' THEN a.updated_at END ASC,
         a.id ASC
LIMIT sqlc.arg(limit_count)::int;

-- name: UpdateArticle :execrows
UPDATE articles
SET slug = $2,
    article_type_id = $3,
    article_level_id = $4,
    section_id = $5,
    owner_id = $6,
    published_version_id = $7,
    draft_version_id = $8,
    sort_order = $9,
    updated_at = $10,
    archived_at = $11,
    deleted_at = $12
WHERE id = $1;
