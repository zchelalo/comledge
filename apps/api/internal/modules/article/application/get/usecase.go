package get

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	catalog      ports.CatalogStore
	contributors ports.ContributorStore
	authorizer   *authorize.Checker
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	catalog ports.CatalogStore,
	contributors ports.ContributorStore,
	authorizer *authorize.Checker,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		catalog:      catalog,
		contributors: contributors,
		authorizer:   authorizer,
		clock:        clock,
	}
}

type Result struct {
	Article      domain.Article
	Version      domain.Version
	Contributors []domain.Contributor
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid article actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		log.Warn(
			"invalid article id",
			zap.String("stage", "validate_input"),
			zap.String("actor_id", actor.String()),
		)
		return Result{}, err
	}
	article, err := uc.articles.ByID(ctx, articleID)
	if err != nil {
		return Result{}, err
	}
	articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return Result{}, err
	}
	if err := uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleView); err != nil {
		return Result{}, err
	}

	versionID := article.PublishedVersionID()
	if draftID := article.DraftVersionID(); draftID != nil {
		if !articleType.RequiresPublication() {
			versionID = draftID
		} else {
			err := uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleEdit)
			if err == nil {
				versionID = draftID
			} else if !errors.Is(err, authorize.ErrForbidden) {
				return Result{}, err
			}
		}
	}
	if versionID == nil {
		return Result{}, ports.ErrVersionNotFound
	}
	version, err := uc.versions.ByID(ctx, *versionID)
	if err != nil {
		return Result{}, err
	}
	if version.ArticleID() != article.ID() {
		return Result{}, ports.ErrVersionNotFound
	}
	contributors, err := uc.contributors.ListByArticle(ctx, article.ID())
	if err != nil {
		return Result{}, err
	}
	return Result{Article: article, Version: version, Contributors: contributors}, nil
}
