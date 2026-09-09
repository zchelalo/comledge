-- name: AssignUserRole :exec
INSERT INTO user_roles (user_id, role_id, assigned_by, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- name: RemoveUserRole :execrows
DELETE FROM user_roles
WHERE user_id = $1
  AND role_id = $2;

-- name: SetUserPermission :exec
INSERT INTO user_permissions (user_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at;

-- name: RemoveUserPermission :execrows
DELETE FROM user_permissions
WHERE user_id = $1
  AND permission_id = $2;
