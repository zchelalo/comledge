-- name: AssignUserRole :execrows
INSERT INTO user_roles (user_id, role_id, assigned_by, created_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, role_id) DO NOTHING;

-- name: RemoveUserRole :execrows
DELETE FROM user_roles
WHERE user_id = $1
  AND role_id = $2;

-- name: SetUserPermission :execrows
INSERT INTO user_permissions (user_id, permission_id, effect, granted_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect,
    granted_by = EXCLUDED.granted_by,
    updated_at = EXCLUDED.updated_at
WHERE user_permissions.effect IS DISTINCT FROM EXCLUDED.effect
   OR user_permissions.granted_by IS DISTINCT FROM EXCLUDED.granted_by;

-- name: RemoveUserPermission :execrows
DELETE FROM user_permissions
WHERE user_id = $1
  AND permission_id = $2;

-- name: ListUserRoles :many
SELECT user_id, role_id, assigned_by, created_at
FROM user_roles
WHERE user_id = $1
ORDER BY role_id;

-- name: ListUserPermissions :many
SELECT user_id, permission_id, effect, granted_by, created_at, updated_at
FROM user_permissions
WHERE user_id = $1;

-- name: ListRolePermissions :many
SELECT role_id, permission_id, effect, created_at, updated_at
FROM role_permissions
WHERE role_id = $1;

-- name: SetRolePermission :execrows
INSERT INTO role_permissions (role_id, permission_id, effect, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (role_id, permission_id) DO UPDATE
SET effect = EXCLUDED.effect, updated_at = EXCLUDED.updated_at
WHERE role_permissions.effect IS DISTINCT FROM EXCLUDED.effect;

-- name: RemoveRolePermission :execrows
DELETE FROM role_permissions
WHERE role_id = $1 AND permission_id = $2;

-- name: LockPermission :one
SELECT id
FROM permissions
WHERE id = $1
FOR UPDATE;

-- name: IsActiveDirectSuperadmin :one
SELECT EXISTS (
    SELECT 1
    FROM user_permissions up
    JOIN users u ON u.id = up.user_id
    WHERE up.user_id = $1
      AND up.permission_id = $2
      AND up.effect = 'allow'
      AND u.deleted_at IS NULL
);

-- name: CountActiveDirectSuperadmins :one
SELECT COUNT(*)
FROM user_permissions up
JOIN users u ON u.id = up.user_id
WHERE up.permission_id = $1
  AND up.effect = 'allow'
  AND u.deleted_at IS NULL;
