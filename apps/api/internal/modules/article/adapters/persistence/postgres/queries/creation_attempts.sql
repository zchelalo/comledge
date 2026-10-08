-- name: ReserveCreationAttempt :execrows
INSERT INTO article_creation_attempts (id, actor_id, idempotency_key, body_hash, article_id, version_id, result_snapshot)
VALUES ($1, $2, $3, $4, $5, $6, NULL)
ON CONFLICT (actor_id, idempotency_key) DO NOTHING;

-- name: SetCreationAttemptResultSnapshot :execrows
UPDATE article_creation_attempts
SET result_snapshot = $3
WHERE actor_id = $1 AND idempotency_key = $2;

-- name: GetCreationAttempt :one
SELECT id, actor_id, idempotency_key, body_hash, article_id, version_id, result_snapshot
FROM article_creation_attempts
WHERE actor_id = $1 AND idempotency_key = $2;
