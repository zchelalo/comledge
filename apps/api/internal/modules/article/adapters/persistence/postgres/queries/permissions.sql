-- name: SetArticleUserPermission :exec
INSERT INTO article_user_permissions (article_id, user_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (article_id, user_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at;

-- name: SetArticleRolePermission :exec
INSERT INTO article_role_permissions (article_id, role_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (article_id, role_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at;

-- name: RemoveArticleUserPermission :execrows
DELETE FROM article_user_permissions
WHERE article_id = $1 AND user_id = $2 AND permission_id = $3;

-- name: RemoveArticleRolePermission :execrows
DELETE FROM article_role_permissions
WHERE article_id = $1 AND role_id = $2 AND permission_id = $3;
