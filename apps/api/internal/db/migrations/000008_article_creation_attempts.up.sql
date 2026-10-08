CREATE TABLE article_creation_attempts (
  id uuid PRIMARY KEY,
  actor_id uuid NOT NULL REFERENCES users(id),
  idempotency_key uuid NOT NULL,
  body_hash varchar(64) NOT NULL,
  article_id uuid NOT NULL,
  version_id uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (actor_id, idempotency_key)
);

CREATE INDEX article_creation_attempts_created_idx
  ON article_creation_attempts (created_at);
