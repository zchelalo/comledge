DROP INDEX IF EXISTS article_files_inline_cleanup_idx;

CREATE INDEX article_files_inline_cleanup_idx
  ON article_files (uploaded_at, id)
  WHERE inline_image AND status = 'available' AND deleted_at IS NULL;
