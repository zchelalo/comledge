-- name: SetArticleUserPermission :execrows
INSERT INTO article_user_permissions (article_id, user_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (article_id, user_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at
WHERE article_user_permissions.effect IS DISTINCT FROM EXCLUDED.effect
   OR article_user_permissions.granted_by IS DISTINCT FROM EXCLUDED.granted_by;

-- name: SetUserArticleTypePermission :execrows
INSERT INTO user_article_type_permissions (user_id, article_type_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (user_id, article_type_id, permission_id) DO UPDATE SET effect=EXCLUDED.effect, granted_by=EXCLUDED.granted_by, updated_at=EXCLUDED.updated_at
WHERE user_article_type_permissions.effect IS DISTINCT FROM EXCLUDED.effect OR user_article_type_permissions.granted_by IS DISTINCT FROM EXCLUDED.granted_by;

-- name: SetRoleArticleTypePermission :execrows
INSERT INTO role_article_type_permissions (role_id, article_type_id, permission_id, effect, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (role_id, article_type_id, permission_id) DO UPDATE SET effect=EXCLUDED.effect, updated_at=EXCLUDED.updated_at
WHERE role_article_type_permissions.effect IS DISTINCT FROM EXCLUDED.effect;

-- name: SetUserArticleLevelPermission :execrows
INSERT INTO user_article_level_permissions (user_id, article_level_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT (user_id, article_level_id, permission_id) DO UPDATE SET effect=EXCLUDED.effect, granted_by=EXCLUDED.granted_by, updated_at=EXCLUDED.updated_at
WHERE user_article_level_permissions.effect IS DISTINCT FROM EXCLUDED.effect OR user_article_level_permissions.granted_by IS DISTINCT FROM EXCLUDED.granted_by;

-- name: SetRoleArticleLevelPermission :execrows
INSERT INTO role_article_level_permissions (role_id, article_level_id, permission_id, effect, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (role_id, article_level_id, permission_id) DO UPDATE SET effect=EXCLUDED.effect, updated_at=EXCLUDED.updated_at
WHERE role_article_level_permissions.effect IS DISTINCT FROM EXCLUDED.effect;

-- name: SetArticleRolePermission :execrows
INSERT INTO article_role_permissions (article_id, role_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (article_id, role_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at
WHERE article_role_permissions.effect IS DISTINCT FROM EXCLUDED.effect
   OR article_role_permissions.granted_by IS DISTINCT FROM EXCLUDED.granted_by;


-- name: RemoveArticleUserPermission :execrows
DELETE FROM article_user_permissions
WHERE article_id = $1 AND user_id = $2 AND permission_id = $3;

-- name: RemoveArticleRolePermission :execrows
DELETE FROM article_role_permissions
WHERE article_id = $1 AND role_id = $2 AND permission_id = $3;

-- name: RemoveUserArticleTypePermission :execrows
DELETE FROM user_article_type_permissions WHERE user_id=$1 AND article_type_id=$2 AND permission_id=$3;
-- name: RemoveRoleArticleTypePermission :execrows
DELETE FROM role_article_type_permissions WHERE role_id=$1 AND article_type_id=$2 AND permission_id=$3;
-- name: RemoveUserArticleLevelPermission :execrows
DELETE FROM user_article_level_permissions WHERE user_id=$1 AND article_level_id=$2 AND permission_id=$3;
-- name: RemoveRoleArticleLevelPermission :execrows
DELETE FROM role_article_level_permissions WHERE role_id=$1 AND article_level_id=$2 AND permission_id=$3;

-- name: ListArticleUserPermissions :many
SELECT g.user_id, g.permission_id, p.key AS permission_key, g.effect, g.granted_by, g.created_at, g.updated_at
FROM article_user_permissions g
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_id = $1
ORDER BY g.user_id, p.key;

-- name: ListArticleRolePermissions :many
SELECT g.role_id, g.permission_id, p.key AS permission_key, g.effect, g.granted_by, g.created_at, g.updated_at
FROM article_role_permissions g
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_id = $1
ORDER BY g.role_id, p.key;

-- name: ListUserArticleTypePermissions :many
SELECT g.user_id, concat_ws(' ', u.first_name, u.second_name, u.first_last_name, u.second_last_name) AS principal_name,
       u.email AS principal_detail, (u.deleted_at IS NOT NULL)::boolean AS principal_inactive,
       g.permission_id, p.key AS permission_key, g.effect, g.granted_by, g.created_at, g.updated_at
FROM user_article_type_permissions g
JOIN users u ON u.id = g.user_id
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_type_id = $1
ORDER BY g.user_id, p.key;

-- name: ListRoleArticleTypePermissions :many
SELECT g.role_id, r.name AS principal_name, r.key AS principal_detail,
       (r.deleted_at IS NOT NULL)::boolean AS principal_inactive,
       g.permission_id, p.key AS permission_key, g.effect, g.created_at, g.updated_at
FROM role_article_type_permissions g
JOIN roles r ON r.id = g.role_id
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_type_id = $1
ORDER BY g.role_id, p.key;

-- name: ListUserArticleLevelPermissions :many
SELECT g.user_id, concat_ws(' ', u.first_name, u.second_name, u.first_last_name, u.second_last_name) AS principal_name,
       u.email AS principal_detail, (u.deleted_at IS NOT NULL)::boolean AS principal_inactive,
       g.permission_id, p.key AS permission_key, g.effect, g.granted_by, g.created_at, g.updated_at
FROM user_article_level_permissions g
JOIN users u ON u.id = g.user_id
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_level_id = $1
ORDER BY g.user_id, p.key;

-- name: ListRoleArticleLevelPermissions :many
SELECT g.role_id, r.name AS principal_name, r.key AS principal_detail,
       (r.deleted_at IS NOT NULL)::boolean AS principal_inactive,
       g.permission_id, p.key AS permission_key, g.effect, g.created_at, g.updated_at
FROM role_article_level_permissions g
JOIN roles r ON r.id = g.role_id
JOIN permissions p ON p.id = g.permission_id
WHERE g.article_level_id = $1
ORDER BY g.role_id, p.key;
