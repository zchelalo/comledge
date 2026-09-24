package listallsections

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID uuid.UUID
	Search  string
	Cursor  string
	Limit   int32
}

type Result struct {
	Sections   []domain.Section
	NextCursor string
	PrevCursor string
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

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return Result{}, err
	}
	sections, next, prev, err := uc.sections.List(ctx, cmd.Search, cmd.Cursor, cmd.Limit)
	if err != nil {
		log.Error(
			"failed to list all sections",
			zap.String("stage", "list_all_sections"),
			zap.Error(err),
		)
		return Result{}, err
	}
	return Result{
		Sections:   sections,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}
