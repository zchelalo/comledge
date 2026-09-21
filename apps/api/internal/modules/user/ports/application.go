package ports

import (
	"context"
	"encoding/json"
	"time"
	"uuid"
)

type AuditAppender interface {
	Append(ctx context.Context, event AuditEvent) error
}

type SessionRevoker interface {
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, now time.Time) error
}

type AuditEvent struct {
	ActorID    uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Metadata   json.RawMessage
	CreatedAt  time.Time
}
