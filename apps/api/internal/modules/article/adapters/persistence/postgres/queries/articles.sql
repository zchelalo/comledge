-- name: CreateArticle :exec
INSERT INTO articles (id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetArticleByID :one
SELECT id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at, metadata_revision
FROM articles
WHERE id = $1
  AND deleted_at IS NULL
  AND archived_at IS NULL;

-- name: GetArticleBySlug :one
SELECT id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at, metadata_revision
FROM articles
WHERE id = (SELECT r.article_id FROM article_slug_routes r WHERE r.slug = $1)
  AND deleted_at IS NULL
  AND archived_at IS NULL;

-- name: GetArticleByIDForUpdate :one
SELECT id, slug, article_type_id, article_level_id, section_id, created_by, owner_id, published_version_id, draft_version_id, sort_order, created_at, updated_at, archived_at, deleted_at, metadata_revision
FROM articles
WHERE id = $1
  AND deleted_at IS NULL
FOR UPDATE;

-- name: ListArticles :many
SELECT a.id, a.slug, a.article_type_id, a.article_level_id, a.section_id, a.created_by, a.owner_id, a.published_version_id, a.draft_version_id, a.sort_order, a.created_at, a.updated_at, a.archived_at, a.deleted_at,
       COALESCE(v.title, '') AS title,
       t.key AS type_key, t.name AS type_name, t.description AS type_description,
       t.owner_can_edit AS type_owner_can_edit,
       t.owner_can_manage_permissions AS type_owner_can_manage_permissions,
       t.requires_publication AS type_requires_publication,
       t.created_at AS type_created_at, t.updated_at AS type_updated_at,
       COALESCE(l.key, '') AS level_key, COALESCE(l.name, '') AS level_name, COALESCE(l.description, '') AS level_description,
       COALESCE(l.sort_order, 0) AS level_sort_order, COALESCE(l.created_at, a.created_at) AS level_created_at, COALESCE(l.updated_at, a.updated_at) AS level_updated_at,
       s.parent_id AS section_parent_id, s.name AS section_name, s.slug AS section_slug,
       s.description AS section_description, s.sort_order AS section_sort_order,
       s.created_by AS section_created_by, s.created_at AS section_created_at, s.updated_at AS section_updated_at
FROM articles a
JOIN article_types t ON t.id = a.article_type_id AND t.deleted_at IS NULL
LEFT JOIN article_levels l ON l.id = a.article_level_id AND l.deleted_at IS NULL
LEFT JOIN sections s ON s.id = a.section_id AND s.deleted_at IS NULL
LEFT JOIN article_versions v ON v.id = CASE
  WHEN sqlc.arg(collection)::text = 'continue' THEN a.draft_version_id
  WHEN NOT t.requires_publication AND a.draft_version_id IS NOT NULL THEN a.draft_version_id
  ELSE COALESCE(a.published_version_id, a.draft_version_id)
END AND v.article_id = a.id
WHERE a.deleted_at IS NULL
  AND a.archived_at IS NULL
  AND (sqlc.narg(section_id)::uuid IS NULL OR a.section_id = sqlc.narg(section_id)::uuid)
  AND (NOT sqlc.arg(section_none)::bool OR a.section_id IS NULL)
  AND (sqlc.narg(article_type_id)::uuid IS NULL OR a.article_type_id = sqlc.narg(article_type_id)::uuid)
  AND (sqlc.narg(article_level_id)::uuid IS NULL OR a.article_level_id = sqlc.narg(article_level_id)::uuid)
  AND (sqlc.narg(owner_id)::uuid IS NULL OR a.owner_id = sqlc.narg(owner_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'owned' OR a.owner_id = sqlc.arg(actor_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'continue' OR a.draft_version_id IS NOT NULL)
  AND (sqlc.arg(collection)::text <> 'contributed' OR EXISTS (
    SELECT 1 FROM article_contributors ac
    WHERE ac.article_id = a.id AND ac.user_id = sqlc.arg(actor_id)::uuid
  ))
  AND (sqlc.arg(allow_all_view)::bool
    OR a.article_type_id = ANY(sqlc.arg(view_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(view_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.view'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.view'
    ))
  AND (NOT t.requires_publication
    OR a.published_version_id IS NOT NULL
    OR sqlc.arg(allow_all_edit)::bool
    OR (a.owner_id = sqlc.arg(actor_id)::uuid AND t.owner_can_edit)
    OR a.article_type_id = ANY(sqlc.arg(edit_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(edit_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.edit'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.edit'
    ))
  AND (sqlc.arg(collection)::text <> 'continue'
    OR sqlc.arg(allow_all_edit)::bool
    OR (a.owner_id = sqlc.arg(actor_id)::uuid AND t.owner_can_edit)
    OR a.article_type_id = ANY(sqlc.arg(edit_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(edit_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.edit'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.edit'
    ))
  AND (sqlc.narg(cursor_id)::uuid IS NULL
    OR ((sqlc.arg(collection)::text = 'continue' OR sqlc.arg(sort)::text = 'updated')
      AND (a.updated_at, a.id) < (sqlc.narg(cursor_updated_at)::timestamptz, sqlc.narg(cursor_id)::uuid))
    OR (sqlc.arg(collection)::text <> 'continue' AND sqlc.arg(sort)::text <> 'updated' AND a.id < sqlc.narg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL
    OR COALESCE(v.title, '') ILIKE '%' || sqlc.narg(search)::text || '%'
    OR (sqlc.arg(in_content)::bool AND COALESCE(v.content_text, '') ILIKE '%' || sqlc.narg(search)::text || '%'))
ORDER BY CASE WHEN sqlc.arg(collection)::text = 'continue' OR sqlc.arg(sort)::text = 'updated' THEN a.updated_at END DESC,
         a.id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticlesPrevious :many
SELECT a.id, a.slug, a.article_type_id, a.article_level_id, a.section_id, a.created_by, a.owner_id, a.published_version_id, a.draft_version_id, a.sort_order, a.created_at, a.updated_at, a.archived_at, a.deleted_at,
       COALESCE(v.title, '') AS title,
       t.key AS type_key, t.name AS type_name, t.description AS type_description,
       t.owner_can_edit AS type_owner_can_edit,
       t.owner_can_manage_permissions AS type_owner_can_manage_permissions,
       t.requires_publication AS type_requires_publication,
       t.created_at AS type_created_at, t.updated_at AS type_updated_at,
       COALESCE(l.key, '') AS level_key, COALESCE(l.name, '') AS level_name, COALESCE(l.description, '') AS level_description,
       COALESCE(l.sort_order, 0) AS level_sort_order, COALESCE(l.created_at, a.created_at) AS level_created_at, COALESCE(l.updated_at, a.updated_at) AS level_updated_at,
       s.parent_id AS section_parent_id, s.name AS section_name, s.slug AS section_slug,
       s.description AS section_description, s.sort_order AS section_sort_order,
       s.created_by AS section_created_by, s.created_at AS section_created_at, s.updated_at AS section_updated_at
FROM articles a
JOIN article_types t ON t.id = a.article_type_id AND t.deleted_at IS NULL
LEFT JOIN article_levels l ON l.id = a.article_level_id AND l.deleted_at IS NULL
LEFT JOIN sections s ON s.id = a.section_id AND s.deleted_at IS NULL
LEFT JOIN article_versions v ON v.id = CASE
  WHEN sqlc.arg(collection)::text = 'continue' THEN a.draft_version_id
  WHEN NOT t.requires_publication AND a.draft_version_id IS NOT NULL THEN a.draft_version_id
  ELSE COALESCE(a.published_version_id, a.draft_version_id)
END AND v.article_id = a.id
WHERE a.deleted_at IS NULL
  AND a.archived_at IS NULL
  AND (sqlc.narg(section_id)::uuid IS NULL OR a.section_id = sqlc.narg(section_id)::uuid)
  AND (NOT sqlc.arg(section_none)::bool OR a.section_id IS NULL)
  AND (sqlc.narg(article_type_id)::uuid IS NULL OR a.article_type_id = sqlc.narg(article_type_id)::uuid)
  AND (sqlc.narg(article_level_id)::uuid IS NULL OR a.article_level_id = sqlc.narg(article_level_id)::uuid)
  AND (sqlc.narg(owner_id)::uuid IS NULL OR a.owner_id = sqlc.narg(owner_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'owned' OR a.owner_id = sqlc.arg(actor_id)::uuid)
  AND (sqlc.arg(collection)::text <> 'continue' OR a.draft_version_id IS NOT NULL)
  AND (sqlc.arg(collection)::text <> 'contributed' OR EXISTS (
    SELECT 1 FROM article_contributors ac
    WHERE ac.article_id = a.id AND ac.user_id = sqlc.arg(actor_id)::uuid
  ))
  AND (sqlc.arg(allow_all_view)::bool
    OR a.article_type_id = ANY(sqlc.arg(view_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(view_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.view'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.view'
    ))
  AND (NOT t.requires_publication
    OR a.published_version_id IS NOT NULL
    OR sqlc.arg(allow_all_edit)::bool
    OR (a.owner_id = sqlc.arg(actor_id)::uuid AND t.owner_can_edit)
    OR a.article_type_id = ANY(sqlc.arg(edit_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(edit_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.edit'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.edit'
    ))
  AND (sqlc.arg(collection)::text <> 'continue'
    OR sqlc.arg(allow_all_edit)::bool
    OR (a.owner_id = sqlc.arg(actor_id)::uuid AND t.owner_can_edit)
    OR a.article_type_id = ANY(sqlc.arg(edit_type_ids)::uuid[])
    OR a.article_level_id = ANY(sqlc.arg(edit_level_ids)::uuid[])
    OR EXISTS (
      SELECT 1
      FROM article_user_permissions aup
      JOIN users u ON u.id = aup.user_id AND u.deleted_at IS NULL
      JOIN permissions p ON p.id = aup.permission_id
      WHERE aup.article_id = a.id
        AND aup.user_id = sqlc.arg(actor_id)::uuid
        AND aup.effect = 'allow'
        AND p.key = 'article.edit'
    )
    OR EXISTS (
      SELECT 1
      FROM article_role_permissions arp
      JOIN permissions p ON p.id = arp.permission_id
      JOIN roles r ON r.id = arp.role_id AND r.deleted_at IS NULL
      JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = sqlc.arg(actor_id)::uuid
      JOIN users u ON u.id = ur.user_id AND u.deleted_at IS NULL
      WHERE arp.article_id = a.id
        AND arp.effect = 'allow'
        AND p.key = 'article.edit'
    ))
  AND (((sqlc.arg(collection)::text = 'continue' OR sqlc.arg(sort)::text = 'updated')
      AND (a.updated_at, a.id) > (sqlc.narg(cursor_updated_at)::timestamptz, sqlc.arg(cursor_id)::uuid))
    OR (sqlc.arg(collection)::text <> 'continue' AND sqlc.arg(sort)::text <> 'updated' AND a.id > sqlc.arg(cursor_id)::uuid))
  AND (sqlc.narg(search)::text IS NULL
    OR COALESCE(v.title, '') ILIKE '%' || sqlc.narg(search)::text || '%'
    OR (sqlc.arg(in_content)::bool AND COALESCE(v.content_text, '') ILIKE '%' || sqlc.narg(search)::text || '%'))
ORDER BY CASE WHEN sqlc.arg(collection)::text = 'continue' OR sqlc.arg(sort)::text = 'updated' THEN a.updated_at END ASC,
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
    metadata_revision = $10,
    updated_at = $11,
    archived_at = $12,
    deleted_at = $13
WHERE id = $1;
