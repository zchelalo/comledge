package listbyentity

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"go.uber.org/zap"
)

type Authorizer interface {
	CheckAuditAccess(ctx context.Context, request AccessRequest) error
}

type AccessRequest struct {
	ActorID    uuid.UUID
	EntityType string
	EntityID   uuid.UUID
}

var ErrInvalidEntityType = apperror.New(
	apperror.InvalidArgument,
	"invalid_entity_type",
	"the audit entity type is invalid",
)

var ErrAuditEntityNotFound = apperror.New(
	apperror.NotFound,
	"audit_entity_not_found",
	"audit entity not found",
)

type UseCase struct {
	audit      ports.AuditStore
	authorizer Authorizer
}

func New(
	audit ports.AuditStore,
	authorizer Authorizer,
) *UseCase {
	return &UseCase{
		audit:      audit,
		authorizer: authorizer,
	}
}

type Result struct {
	Events     []domain.AuditEvent
	NextCursor string
	PrevCursor string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	if cmd.Limit <= 0 {
		return Result{}, apperror.ErrInvalidLimit
	}

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if !knownEntityType(cmd.EntityType) {
		return Result{}, ErrInvalidEntityType
	}
	err = uc.authorizer.CheckAuditAccess(
		ctx,
		AccessRequest{
			ActorID:    actor.UUID(),
			EntityType: cmd.EntityType,
			EntityID:   cmd.EntityID,
		},
	)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to authorize audit access",
			zap.String("stage", "authorize"),
			zap.String("actor_id", actor.String()),
			zap.String("entity_type", cmd.EntityType),
		)
		return Result{}, err
	}
	events, next, prev, err := uc.audit.ListByEntity(
		ctx,
		cmd.EntityType,
		cmd.EntityID,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list audit events",
			zap.String("stage", "list_audit"),
			zap.String("entity_type", cmd.EntityType),
		)
		return Result{}, err
	}
	return Result{
		Events:     events,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}

func knownEntityType(entityType string) bool {
	switch entityType {
	case "article", "user", "role", "permission", "article_type", "article_level", "section":
		return true
	default:
		return false
	}
}
