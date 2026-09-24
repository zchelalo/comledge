package getsectionbyslug

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Command struct {
	ActorID uuid.UUID
	Slug    string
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
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Section{}, err
	}
	slug, err := domain.NewSlug(cmd.Slug)
	if err != nil {
		return domain.Section{}, apperror.Wrap(
			"article.GetSectionBySlug",
			apperror.InvalidArgument,
			"invalid_slug",
			"invalid section slug",
			err,
		)
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return domain.Section{}, err
	}
	return uc.sections.BySlug(ctx, slug)
}
