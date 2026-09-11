package ports

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type AuditAppender interface {
	Append(ctx context.Context, event AuditEvent) error
}

type AuditEvent struct {
	ActorID    domain.UserID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Metadata   json.RawMessage
	CreatedAt  time.Time
}

type ArticleVersionNumberReader interface {
	NextVersionNumber(ctx context.Context, articleID domain.ArticleID) (int, error)
}
