CREATE TABLE article_contributors (
  article_id uuid NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  first_contributed_at timestamptz NOT NULL,
  last_contributed_at timestamptz NOT NULL,
  PRIMARY KEY (article_id, user_id),
  CHECK (last_contributed_at >= first_contributed_at)
);

CREATE INDEX article_contributors_user_recency_idx
  ON article_contributors (user_id, last_contributed_at DESC, article_id DESC);

CREATE INDEX articles_draft_recency_idx
  ON articles (updated_at DESC, id DESC)
  WHERE draft_version_id IS NOT NULL AND archived_at IS NULL AND deleted_at IS NULL;

WITH contributions AS (
  SELECT id AS article_id, created_by AS user_id, created_at AS contributed_at
  FROM articles
  UNION ALL
  SELECT article_id, created_by, created_at
  FROM article_versions
  UNION ALL
  SELECT article_id, last_updated_by, updated_at
  FROM article_versions
  UNION ALL
  SELECT ae.entity_id AS article_id, ae.actor_user_id AS user_id, ae.created_at
  FROM audit_events ae
  JOIN articles a ON a.id = ae.entity_id
  WHERE ae.entity_type = 'article'
    AND ae.action IN ('article.created', 'article.edited', 'article.published')
    AND ae.entity_id IS NOT NULL
    AND ae.actor_user_id IS NOT NULL
)
INSERT INTO article_contributors (article_id, user_id, first_contributed_at, last_contributed_at)
SELECT article_id, user_id, MIN(contributed_at), MAX(contributed_at)
FROM contributions
WHERE user_id IS NOT NULL
GROUP BY article_id, user_id
ON CONFLICT (article_id, user_id) DO UPDATE
SET first_contributed_at = LEAST(article_contributors.first_contributed_at, EXCLUDED.first_contributed_at),
    last_contributed_at = GREATEST(article_contributors.last_contributed_at, EXCLUDED.last_contributed_at);
