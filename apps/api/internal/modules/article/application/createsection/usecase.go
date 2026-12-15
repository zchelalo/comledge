package createsection

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var errInvalidSlug = apperror.New(
	apperror.InvalidArgument,
	"invalid_slug",
	"invalid section slug",
)

type Command struct {
	ActorID     uuid.UUID
	ParentID    *uuid.UUID
	Name        string
	Slug        string
	Description string
	SortOrder   int
}

type UseCase struct {
	sections     ports.SectionStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	sections ports.SectionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		sections:     sections,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.Section, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Section{}, err
	}

	if err := uc.authorizer.CheckGlobal(
		ctx,
		actor,
		permissions.SectionManage,
	); err != nil {
		return domain.Section{}, err
	}

	id, err := domain.NewSectionID(uc.ids.NewUUID())
	if err != nil {
		return domain.Section{}, err
	}

	slug, err := domain.NewSlug(cmd.Slug)
	if err != nil {
		return domain.Section{}, errInvalidSlug.Because(err)
	}

	var parent *domain.SectionID
	if cmd.ParentID != nil {
		value, err := domain.NewSectionID(*cmd.ParentID)
		if err != nil {
			return domain.Section{}, err
		}
		if value.UUID() == id.UUID() {
			return domain.Section{}, ports.ErrSectionSelfParent
		}
		parent = &value
	}

	now := uc.clock.Now()
	value := domain.NewSection(
		id,
		parent,
		cmd.Name,
		slug,
		cmd.Description,
		cmd.SortOrder,
		actor,
		now,
	)

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if parent != nil {
			if _, err := uc.sections.ByIDForUpdate(ctx, *parent); err != nil {
				return err
			}
		}
		if err := uc.sections.Create(ctx, value); err != nil {
			return err
		}
		entityID := id.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "section.created",
			EntityType: "section",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create section",
			zap.String("stage", "create_section"),
			zap.String("section_id", id.String()),
		)
		return domain.Section{}, err
	}

	log.Info(
		"section created",
		zap.String("stage", "create_section_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("section_id", id.String()),
	)
	return value, nil
}
