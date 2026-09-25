package listdirectory

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	Kind      string
	Search    string
	Cursor    string
	Limit     int32
}

type Result struct {
	Users       []ports.DirectoryUser
	Roles       []ports.DirectoryRole
	Permissions []ports.DirectoryPermission
	NextCursor  string
	PrevCursor  string
}

type UseCase struct {
	articles   ports.ArticleStore
	catalog    ports.CatalogStore
	directory  ports.DirectoryStore
	authorizer *authorize.Checker
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	directory ports.DirectoryStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		articles: articles, catalog: catalog, directory: directory, authorizer: authorizer,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return Result{}, err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		return Result{}, err
	}
	article, err := useCase.articles.ByID(ctx, articleID)
	if err != nil {
		return Result{}, err
	}
	articleType, err := useCase.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return Result{}, err
	}
	if err = useCase.authorizer.CheckVisibleArticle(
		ctx,
		actor,
		article,
		articleType,
		permissions.ArticleManagePermissions,
	); err != nil {
		return Result{}, err
	}
	switch command.Kind {
	case "users":
		items, listErr := useCase.directory.Users(ctx, command.Search, command.Cursor, command.Limit)
		return Result{Users: items.Items, NextCursor: items.NextCursor, PrevCursor: items.PrevCursor}, listErr
	case "roles":
		items, listErr := useCase.directory.Roles(ctx, command.Search, command.Cursor, command.Limit)
		return Result{Roles: items.Items, NextCursor: items.NextCursor, PrevCursor: items.PrevCursor}, listErr
	default:
		items, listErr := useCase.directory.Permissions(ctx, command.Search, command.Cursor, command.Limit)
		return Result{Permissions: items.Items, NextCursor: items.NextCursor, PrevCursor: items.PrevCursor}, listErr
	}
}
