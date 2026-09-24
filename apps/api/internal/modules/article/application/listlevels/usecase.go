package listlevels

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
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
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(catalog ports.CatalogStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{catalog: catalog, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return Result{}, err
	}
	items, next, prev, err := uc.catalog.ListArticleLevels(ctx, cmd.Search, cmd.Cursor, cmd.Limit)
	if err != nil {
		return Result{}, err
	}
	return Result{Levels: items, NextCursor: next, PrevCursor: prev}, nil
}
