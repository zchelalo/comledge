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

type AuditEvent struct {
	ActorID    uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Metadata   json.RawMessage
	CreatedAt  time.Time
}
