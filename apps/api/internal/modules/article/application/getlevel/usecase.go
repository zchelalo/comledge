package getlevel

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Command struct{ ActorID, LevelID uuid.UUID }

type UseCase struct {
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(catalog ports.CatalogStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{catalog: catalog, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.ArticleLevel, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return domain.ArticleLevel{}, err
	}
	id, err := domain.NewArticleLevelID(cmd.LevelID)
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	return uc.catalog.ArticleLevelByID(ctx, id)
}
