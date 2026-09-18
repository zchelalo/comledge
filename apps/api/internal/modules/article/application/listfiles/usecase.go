package listfiles

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type UseCase struct {
	articles   ports.ArticleStore
	files      ports.FileStore
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(
	articles ports.ArticleStore,
	files ports.FileStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		articles:   articles,
		files:      files,
		catalog:    catalog,
		authorizer: authorizer,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) ([]domain.ArticleFile, error) {
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return nil, err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		return nil, err
	}
	_, err = filecommon.AuthorizeArticle(
		ctx,
		useCase.articles,
		useCase.catalog,
		useCase.authorizer,
		actor,
		articleID,
		permissions.ArticleView,
		false,
	)
	if err != nil {
		return nil, err
	}
	return useCase.files.ListByArticle(ctx, articleID, 100)
}
