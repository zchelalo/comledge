package listleveloptions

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
	Levels     []domain.ArticleLevel
	NextCursor string
	PrevCursor string
}

type UseCase struct {
	catalog ports.CatalogStore
}

func New(catalog ports.CatalogStore) *UseCase {
	return &UseCase{catalog: catalog}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	result, err := uc.execute(ctx, cmd)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list article level options",
			zap.String("stage", "list_level_options"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"article level options listed",
		zap.String("stage", "list_level_options_complete"),
		zap.String("actor_id", cmd.ActorID.String()),
	)
	return result, nil
}

func (uc *UseCase) execute(ctx context.Context, cmd Command) (Result, error) {
	if _, err := domain.NewUserID(cmd.ActorID); err != nil {
		return Result{}, err
	}
	items, next, prev, err := uc.catalog.ListArticleLevels(
		ctx,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Levels:     items,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}
