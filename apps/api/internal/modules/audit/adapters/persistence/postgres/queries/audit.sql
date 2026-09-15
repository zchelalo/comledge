-- name: AppendAuditEvent :exec
INSERT INTO audit_events (id, actor_user_id, action, entity_type, entity_id, metadata, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAuditEventsByEntity :many
SELECT id, actor_user_id, action, entity_type, entity_id, metadata, created_at
FROM audit_events
WHERE entity_type = $1
  AND entity_id = $2
  AND (sqlc.narg(cursor_id)::uuid IS NULL OR id < sqlc.narg(cursor_id)::uuid)
ORDER BY id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListAuditEventsByEntityPrevious :many
SELECT id, actor_user_id, action, entity_type, entity_id, metadata, created_at
FROM audit_events
WHERE entity_type = $1
  AND entity_id = $2
  AND id > sqlc.arg(cursor_id)::uuid
ORDER BY id ASC
LIMIT sqlc.arg(limit_count)::int;
