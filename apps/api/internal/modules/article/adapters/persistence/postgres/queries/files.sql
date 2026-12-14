-- name: CreateArticleFile :exec
INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);

-- name: GetArticleFileByID :one
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files WHERE id = $1;

-- name: GetArticleFileByIDForUpdate :one
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files WHERE id = $1 FOR UPDATE;

-- name: ListArticleAttachments :many
-- Only normal attachments are listed. Inline editor images are resolved
-- individually and must not appear in the article resources section.
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files
WHERE article_id = $1
  AND status = 'available'
  AND deleted_at IS NULL
  AND NOT inline_image
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListArticleFilesByIDs :many
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files
WHERE article_id = $1 AND id = ANY(sqlc.arg(file_ids)::uuid[]) AND deleted_at IS NULL;

-- name: ListAvailableArticleFilesByIDsForArticle :many
-- Export embeds images from this list, so it only returns files that may be
-- read: attachments pending confirmation, errored, or deleted are excluded.
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files
WHERE article_id = sqlc.arg(article_id)
  AND id = ANY(sqlc.arg(file_ids)::uuid[])
  AND status = 'available'
  AND deleted_at IS NULL;

-- name: ListStaleArticleFilesForCleanup :many
-- Uploading rows keep the plain created_at eligibility. Errored rows only
-- reappear after the retry cooldown. Ordering by updated_at sends a file that
-- just failed to the back of the queue, so a permanently failing object cannot
-- reclaim the front once its cooldown elapses and starve the rest.
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files
WHERE status IN ('uploading', 'error')
  AND deleted_at IS NULL
  AND created_at < sqlc.arg(created_before)
  AND (status = 'uploading' OR updated_at < sqlc.arg(retry_before))
ORDER BY updated_at, id
LIMIT sqlc.arg(limit_count)::int;

-- name: ListStaleInlineImagesForCleanup :many
-- Confirmed inline images are aged from uploaded_at, not created_at, so a late
-- confirmation is not immediately eligible. References are normalized so any
-- valid UUID representation keeps the file.
SELECT id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, created_at, updated_at, deleted_at, inline_image, storage_delete_after, storage_deleted_at
FROM article_files
WHERE article_files.inline_image
  AND article_files.status = 'available'
  AND article_files.deleted_at IS NULL
  AND article_files.uploaded_at IS NOT NULL
  AND article_files.uploaded_at < $1
  AND NOT EXISTS (
    SELECT 1
    FROM article_versions v,
         jsonb_path_query(v.content_json, '$.**.attrs.file_id') AS ref(value)
    WHERE v.article_id = article_files.article_id
      AND replace(replace(replace(lower(ref.value #>> '{}'), '-', ''), '{', ''), '}', '') =
          replace(lower(article_files.id::text), '-', '')
  )
ORDER BY article_files.uploaded_at, article_files.id
LIMIT $2;

-- name: UpdateArticleFile :execrows
UPDATE article_files
SET size_bytes = $2, status = $3, uploaded_at = $4, updated_at = $5, deleted_at = $6, storage_delete_after = $7, storage_deleted_at = $8
WHERE id = $1;

-- name: ListDueArticleFileStorageDeletions :many
-- Pending object deletions are ordered by their next attempt so a permanently
-- failing object is retried without starving the rest of the queue.
SELECT id, storage_path, storage_delete_after
FROM article_files
WHERE storage_delete_after IS NOT NULL
  AND storage_deleted_at IS NULL
  AND storage_delete_after <= sqlc.arg(due_before)
ORDER BY storage_delete_after, id
LIMIT sqlc.arg(limit_count)::int;

-- name: ClaimArticleFileStorageDeletion :execrows
-- The previous attempt timestamp acts as the claim token: only one worker can
-- move the row from that value to its new claim deadline.
UPDATE article_files
SET storage_delete_after = sqlc.arg(claimed_until), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND storage_deleted_at IS NULL
  AND storage_delete_after = sqlc.arg(attempted_at);

-- name: CompleteArticleFileStorageDeletion :execrows
UPDATE article_files
SET storage_delete_after = NULL, storage_deleted_at = sqlc.arg(deleted_at), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND storage_deleted_at IS NULL
  AND storage_delete_after = sqlc.arg(attempted_at);

-- name: DeferArticleFileStorageDeletion :execrows
UPDATE article_files
SET storage_delete_after = sqlc.arg(retry_at), updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id)
  AND storage_deleted_at IS NULL
  AND storage_delete_after = sqlc.arg(attempted_at);
