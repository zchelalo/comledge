package listsectionoptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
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
	sections ports.SectionStore
}

func New(sections ports.SectionStore) *UseCase {
	return &UseCase{sections: sections}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	result, err := uc.execute(ctx, cmd)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list article section options",
			zap.String("stage", "list_section_options"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"article section options listed",
		zap.String("stage", "list_section_options_complete"),
		zap.String("actor_id", cmd.ActorID.String()),
	)
	return result, nil
}

func (uc *UseCase) execute(ctx context.Context, cmd Command) (Result, error) {
	if _, err := domain.NewUserID(cmd.ActorID); err != nil {
		return Result{}, err
	}
	items, next, prev, err := uc.sections.List(
		ctx,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Sections:   items,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}
