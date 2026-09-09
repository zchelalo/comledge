-- name: ArticleUserExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND deleted_at IS NULL);

-- name: ArticleRoleExists :one
SELECT EXISTS (SELECT 1 FROM roles WHERE id = $1 AND deleted_at IS NULL);

-- name: ArticlePermissionExists :one
SELECT EXISTS (SELECT 1 FROM permissions WHERE id = $1);
