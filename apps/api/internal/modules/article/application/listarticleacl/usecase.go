package listarticleacl

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type (
	Command struct{ ActorID, ArticleID uuid.UUID }
	Result  struct{ Users, Roles []ports.ACLGrant }
	UseCase struct {
		articles   ports.ArticleStore
		catalog    ports.CatalogStore
		grants     ports.PermissionStore
		authorizer *authorize.Checker
	}
)

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	grants ports.PermissionStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{articles: articles, catalog: catalog, grants: grants, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	id, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return Result{}, err
	}
	article, err := uc.articles.ByID(ctx, id)
	if err != nil {
		return Result{}, err
	}
	typeValue, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return Result{}, err
	}
	if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, typeValue, permissions.ArticleManagePermissions); err != nil {
		return Result{}, err
	}
	users, err := uc.grants.ListArticleUserPermissions(ctx, id)
	if err != nil {
		return Result{}, err
	}
	roles, err := uc.grants.ListArticleRolePermissions(ctx, id)
	if err != nil {
		return Result{}, err
	}
	return Result{Users: users, Roles: roles}, nil
}
