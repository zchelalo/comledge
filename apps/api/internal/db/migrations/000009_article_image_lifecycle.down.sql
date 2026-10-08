DROP INDEX IF EXISTS article_files_inline_cleanup_idx;

ALTER TABLE article_files
  DROP COLUMN inline_image;

ALTER TABLE article_creation_attempts
  DROP COLUMN result_snapshot;
