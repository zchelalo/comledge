-- name: LoadGlobalAuthorization :many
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
