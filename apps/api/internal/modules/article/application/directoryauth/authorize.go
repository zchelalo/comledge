package directoryauth

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Access struct {
	ActorID   domain.UserID
	ArticleID domain.ArticleID
}

// Authorize checks that the actor can see the article and manage its
// contextual permissions. Directory listings share this check before exposing
// users, roles, or permissions for the article scope.
func Authorize(
	ctx context.Context,
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	actorID uuid.UUID,
	articleID uuid.UUID,
) (Access, error) {
	actor, err := domain.NewUserID(actorID)
	if err != nil {
		return Access{}, err
	}
	parsedArticleID, err := domain.NewArticleID(articleID)
	if err != nil {
		return Access{}, err
	}
	article, err := articles.ByID(ctx, parsedArticleID)
	if err != nil {
		return Access{}, err
	}
	articleType, err := catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return Access{}, err
	}
	if err = authorizer.CheckVisibleArticle(
		ctx,
		actor,
		article,
		articleType,
		permissions.ArticleManagePermissions,
	); err != nil {
		return Access{}, err
	}
	return Access{ActorID: actor, ArticleID: parsedArticleID}, nil
}
