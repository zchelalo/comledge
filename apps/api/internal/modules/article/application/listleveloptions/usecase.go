package listleveloptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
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
