package listfiles

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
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

type Result struct {
	Files      []domain.ArticleFile
	NextCursor string
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	if command.Limit <= 0 {
		return Result{}, apperror.ErrInvalidLimit
	}
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return Result{}, err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		return Result{}, err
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
		return Result{}, err
	}
	files, next, err := useCase.files.ListByArticle(
		ctx,
		articleID,
		command.Cursor,
		command.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{Files: files, NextCursor: next}, nil
}
