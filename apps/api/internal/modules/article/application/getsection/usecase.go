package getsection

import (
	"context"
	"errors"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

// Command carries the raw path identifier. A section is addressable by ID or
// slug, and resolving that belongs to the use case rather than the transport.
type Command struct {
	ActorID    uuid.UUID
	Identifier string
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

	// Only a missing ID falls back to the slug: a permission, validation, or
	// infrastructure failure must surface instead of triggering another lookup.
	if id, parseErr := uuid.Parse(cmd.Identifier); parseErr == nil {
		if id == uuid.Nil() {
			// A nil UUID is a path value the client chose: answer like any other
			// unknown identifier instead of failing while building the value.
			return domain.Section{}, ports.ErrSectionNotFound
		}
		sectionID, idErr := domain.NewSectionID(id)
		if idErr != nil {
			return domain.Section{}, idErr
		}
		value, byIDErr := uc.sections.ByID(ctx, sectionID)
		if byIDErr == nil {
			return value, nil
		}
		if !errors.Is(byIDErr, ports.ErrSectionNotFound) {
			log.Error(
				"failed to load section",
				zap.String("stage", "load_section"),
				zap.String("section_id", sectionID.String()),
				zap.Error(byIDErr),
			)
			return domain.Section{}, byIDErr
		}
	}

	slug, slugErr := domain.NewSlug(cmd.Identifier)
	if slugErr != nil {
		return domain.Section{}, apperror.Wrap(
			"article.GetSection",
			apperror.InvalidArgument,
			"invalid_slug",
			"invalid section slug",
			slugErr,
		)
	}

	value, err := uc.sections.BySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, ports.ErrSectionNotFound) {
			log.Warn(
				"section not found",
				zap.String("stage", "load_section"),
				zap.String("slug", slug.String()),
			)
		} else {
			log.Error(
				"failed to load section",
				zap.String("stage", "load_section"),
				zap.String("slug", slug.String()),
				zap.Error(err),
			)
		}
		return domain.Section{}, err
	}

	return value, nil
}
