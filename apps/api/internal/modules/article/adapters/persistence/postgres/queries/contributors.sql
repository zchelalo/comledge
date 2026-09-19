-- name: UpsertArticleContributor :exec
INSERT INTO article_contributors (article_id, user_id, first_contributed_at, last_contributed_at)
VALUES ($1, $2, $3, $3)
ON CONFLICT (article_id, user_id) DO UPDATE
SET first_contributed_at = LEAST(article_contributors.first_contributed_at, EXCLUDED.first_contributed_at),
    last_contributed_at = GREATEST(article_contributors.last_contributed_at, EXCLUDED.last_contributed_at);

-- name: ListArticleContributors :many
SELECT user_id, first_contributed_at, last_contributed_at
FROM article_contributors
WHERE article_id = $1
ORDER BY first_contributed_at, user_id;

-- name: ListContributorEmails :many
SELECT id, email
FROM users
WHERE id = ANY(sqlc.arg(user_ids)::uuid[]);
