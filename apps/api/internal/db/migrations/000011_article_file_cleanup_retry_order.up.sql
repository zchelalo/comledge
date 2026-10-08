CREATE INDEX article_files_cleanup_retry_idx
  ON article_files (updated_at, id)
  WHERE status IN ('uploading', 'error') AND deleted_at IS NULL;
