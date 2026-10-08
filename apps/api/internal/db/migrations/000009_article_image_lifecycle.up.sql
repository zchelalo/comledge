ALTER TABLE article_creation_attempts
  ADD COLUMN result_snapshot jsonb;

ALTER TABLE article_files
  ADD COLUMN inline_image boolean NOT NULL DEFAULT false;

CREATE INDEX article_files_inline_cleanup_idx
  ON article_files (created_at, id)
  WHERE inline_image AND status = 'available' AND deleted_at IS NULL;
