CREATE TABLE article_external_links (
  id uuid PRIMARY KEY,
  article_id uuid NOT NULL REFERENCES articles(id),
  label varchar(200) NOT NULL,
  url varchar(2048) NOT NULL,
  created_by uuid NOT NULL REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  deleted_at timestamptz
);

CREATE INDEX article_external_links_article_id_idx
  ON article_external_links (article_id, id DESC)
  WHERE deleted_at IS NULL;

CREATE INDEX article_files_attachment_list_idx
  ON article_files (article_id, id DESC)
  WHERE status = 'available' AND NOT inline_image AND deleted_at IS NULL;
