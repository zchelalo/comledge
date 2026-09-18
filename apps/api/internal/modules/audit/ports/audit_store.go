package ports

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
)

type AuditStore interface {
	Append(ctx context.Context, event domain.AuditEvent) error
	ListByEntity(
		ctx context.Context,
		entityType string,
		entityID uuid.UUID,
		cursor string,
		limit int32,
	) ([]domain.AuditEvent, string, string, error)
}
