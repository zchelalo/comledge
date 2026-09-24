package getlevelbykey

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
	Key     string
}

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
	key, err := domain.ValidateCatalogKey(cmd.Key)
	if err != nil {
		return domain.ArticleLevel{}, apperror.Wrap(
			"article.GetLevelByKey",
			apperror.InvalidArgument,
			"invalid_article_level_key",
			"article level key is invalid",
			err,
		)
	}
	return uc.catalog.ArticleLevelByKey(ctx, key)
}
