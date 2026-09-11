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
