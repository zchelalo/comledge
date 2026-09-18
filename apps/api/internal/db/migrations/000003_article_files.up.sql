CREATE TYPE article_file_status AS ENUM ('uploading', 'available', 'error', 'deleted');

CREATE TABLE article_files (
  id uuid PRIMARY KEY,
  article_id uuid NOT NULL REFERENCES articles(id),
  original_name varchar(255) NOT NULL,
  storage_path varchar(1024) NOT NULL UNIQUE,
  mime_type varchar(100) NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes > 0),
  status article_file_status NOT NULL,
  storage_provider varchar(50) NOT NULL,
  uploaded_by uuid NOT NULL REFERENCES users(id),
  uploaded_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE INDEX article_files_article_created_idx
  ON article_files (article_id, created_at DESC, id DESC)
  WHERE deleted_at IS NULL;

CREATE INDEX article_files_cleanup_created_idx
  ON article_files (created_at, id)
  WHERE status IN ('uploading', 'error') AND deleted_at IS NULL;
