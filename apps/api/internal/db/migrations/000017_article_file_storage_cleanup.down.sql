DROP INDEX IF EXISTS article_files_storage_cleanup_idx;

ALTER TABLE article_files
  DROP COLUMN IF EXISTS storage_deleted_at,
  DROP COLUMN IF EXISTS storage_delete_after;
