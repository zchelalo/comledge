package listoptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type Command struct {
	ActorID uuid.UUID
	Kind    string
	Search  string
	Cursor  string
	Limit   int32
}

type Result struct {
	Types      []domain.ArticleType
	Levels     []domain.ArticleLevel
	Sections   []domain.Section
	NextCursor string
	PrevCursor string
}

type UseCase struct {
	catalog  ports.CatalogStore
	sections ports.SectionStore
}

func New(catalog ports.CatalogStore, sections ports.SectionStore) *UseCase {
	return &UseCase{catalog: catalog, sections: sections}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	if _, err := domain.NewUserID(command.ActorID); err != nil {
		return Result{}, err
	}
	switch command.Kind {
	case "types":
		items, next, previous, err := useCase.catalog.ListArticleTypes(
			ctx,
			command.Search,
			command.Cursor,
			command.Limit,
		)
		return Result{Types: items, NextCursor: next, PrevCursor: previous}, err
	case "levels":
		items, next, previous, err := useCase.catalog.ListArticleLevels(
			ctx,
			command.Search,
			command.Cursor,
			command.Limit,
		)
		return Result{Levels: items, NextCursor: next, PrevCursor: previous}, err
	default:
		items, next, previous, err := useCase.sections.List(
			ctx,
			command.Search,
			command.Cursor,
			command.Limit,
		)
		return Result{Sections: items, NextCursor: next, PrevCursor: previous}, err
	}
}
