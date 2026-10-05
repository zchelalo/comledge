-- name: CreateArticleFile :exec
INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetArticleFileByID :one
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at
FROM article_files WHERE id = $1;

-- name: GetArticleFileByIDForUpdate :one
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at
FROM article_files WHERE id = $1 FOR UPDATE;

-- name: ListArticleFiles :many
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at
FROM article_files
WHERE article_id = $1 AND status = 'available' AND deleted_at IS NULL
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- name: ListArticleFilesByIDsForArticle :many
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at
FROM article_files
WHERE article_id = sqlc.arg(article_id)
  AND id = ANY(sqlc.arg(file_ids)::uuid[]);

-- name: ListStaleArticleFilesForCleanup :many
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at
FROM article_files
WHERE status IN ('uploading', 'error') AND deleted_at IS NULL AND created_at < $1
ORDER BY created_at, id
LIMIT $2;

-- name: UpdateArticleFile :execrows
UPDATE article_files
SET size_bytes = $2, status = $3, uploaded_at = $4, updated_at = $5, deleted_at = $6
WHERE id = $1;
