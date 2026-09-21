-- name: LoadArticleGlobalRules :many
SELECT p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL;

-- name: LoadArticleTypeRules :many
SELECT p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_article_type_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND up.article_type_id = $2
UNION ALL
SELECT p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_article_type_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND rp.article_type_id = $2;

-- name: LoadArticleLevelRules :many
SELECT p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_article_level_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND up.article_level_id = $2
UNION ALL
SELECT p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_article_level_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND rp.article_level_id = $2;

-- name: LoadArticleRules :many
SELECT p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN article_user_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND up.article_id = $2
UNION ALL
SELECT p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN article_role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL AND rp.article_id = $2;

-- name: LoadArticleScopeRules :many
SELECT 'global'::text AS scope, NULL::uuid AS scope_id,
       p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT 'global'::text AS scope, NULL::uuid AS scope_id,
       p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT 'type'::text AS scope, up.article_type_id AS scope_id,
       p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_article_type_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT 'type'::text AS scope, rp.article_type_id AS scope_id,
       p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_article_type_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT 'level'::text AS scope, up.article_level_id AS scope_id,
       p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN user_article_level_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL
UNION ALL
SELECT 'level'::text AS scope, rp.article_level_id AS scope_id,
       p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN role_article_level_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = $1 AND u.deleted_at IS NULL;

-- name: LoadArticleRulesBatch :many
SELECT up.article_id, p.key AS permission_key, up.effect, NULL::uuid AS role_id
FROM users u
JOIN article_user_permissions up ON up.user_id = u.id
JOIN permissions p ON p.id = up.permission_id
WHERE u.id = sqlc.arg(user_id)
  AND u.deleted_at IS NULL
  AND up.article_id = ANY(sqlc.arg(article_ids)::uuid[])
UNION ALL
SELECT rp.article_id, p.key AS permission_key, rp.effect, r.id AS role_id
FROM users u
JOIN user_roles ur ON ur.user_id = u.id
JOIN roles r ON r.id = ur.role_id AND r.deleted_at IS NULL
JOIN article_role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = sqlc.arg(user_id)
  AND u.deleted_at IS NULL
  AND rp.article_id = ANY(sqlc.arg(article_ids)::uuid[]);

-- name: ArticlePermissionKeyByID :one
SELECT key FROM permissions WHERE id = $1;

-- name: LockArticleUserReference :one
SELECT id FROM users WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;

-- name: LockArticleRoleReference :one
SELECT id FROM roles WHERE id = $1 AND deleted_at IS NULL FOR UPDATE;
