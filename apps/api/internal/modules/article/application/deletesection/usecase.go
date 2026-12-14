package deletesection

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID   uuid.UUID
	SectionID uuid.UUID
}

type UseCase struct {
	sections     ports.SectionStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	sections ports.SectionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		sections:     sections,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	sectionID, err := domain.NewSectionID(cmd.SectionID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(
		ctx,
		actor,
		permissions.SectionManage,
	); err != nil {
		return err
	}

	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		value, err := uc.sections.ByIDForUpdate(ctx, sectionID)
		if err != nil {
			return err
		}
		value.SoftDelete(now)
		if err := uc.sections.Update(ctx, value); err != nil {
			return err
		}
		entityID := sectionID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "section.deleted",
			EntityType: "section",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to delete section",
			zap.String("stage", "delete_section"),
			zap.String("section_id", sectionID.String()),
		)
		return err
	}
	log.Info(
		"section deleted",
		zap.String("stage", "delete_section_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("section_id", sectionID.String()),
	)
	return err
}
