package getsection

import (
	"context"
	"errors"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID   uuid.UUID
	SectionID uuid.UUID
}

type UseCase struct {
	sections   ports.SectionStore
	authorizer *authorize.Checker
}

func New(
	sections ports.SectionStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		sections:   sections,
		authorizer: authorizer,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.Section, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Section{}, err
	}

	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return domain.Section{}, err
	}

	sectionID, err := domain.NewSectionID(cmd.SectionID)
	if err != nil {
		return domain.Section{}, err
	}

	value, err := uc.sections.ByID(ctx, sectionID)
	if err != nil {
		if errors.Is(err, ports.ErrSectionNotFound) {
			log.Warn(
				"section not found",
				zap.String("stage", "load_section"),
				zap.String("section_id", sectionID.String()),
			)
		} else {
			log.Error(
				"failed to load section",
				zap.String("stage", "load_section"),
				zap.String("section_id", sectionID.String()),
				zap.Error(err),
			)
		}
		return domain.Section{}, err
	}

	return value, nil
}
