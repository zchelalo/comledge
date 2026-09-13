package publish

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

type Result struct {
	Article domain.Article
	Version domain.Version
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid publish actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}

	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		log.Warn(
			"invalid article id for publish",
			zap.String("stage", "validate_input"),
			zap.String("actor_id", actor.String()),
		)
		return Result{}, err
	}

	var result Result
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			log.Error(
				"failed to load article for update",
				zap.String("stage", "load_article"),
				zap.String("article_id", articleID.String()),
				zap.Error(err),
			)
			return err
		}

		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticlePublish); err != nil {
			return err
		}

		if article.DraftVersionID() == nil {
			log.Warn(
				"article has no draft to publish",
				zap.String("stage", "load_draft"),
				zap.String("article_id", article.ID().String()),
			)
			return domain.ErrVersionNotPublishable
		}

		version, err := uc.versions.ByIDForUpdate(ctx, *article.DraftVersionID())
		if err != nil {
			return err
		}

		now := uc.clock.Now()
		if err = version.Publish(now); err != nil {
			return err
		}
		if err = article.PublishVersion(version, now); err != nil {
			return err
		}
		if err = uc.versions.Update(ctx, version); err != nil {
			log.Error(
				"failed to update published version",
				zap.String("stage", "update_version"),
				zap.String("version_id", version.ID().String()),
				zap.Error(err),
			)
			return err
		}
		if err = uc.articles.Update(ctx, article); err != nil {
			log.Error(
				"failed to update published article",
				zap.String("stage", "update_article"),
				zap.String("article_id", article.ID().String()),
				zap.Error(err),
			)
			return err
		}
		id := article.ID().UUID()
		if err = uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.published",
			EntityType: "article",
			EntityID:   &id,
			CreatedAt:  now,
		}); err != nil {
			log.Error(
				"failed to append publication audit",
				zap.String("stage", "append_audit"),
				zap.String("article_id", article.ID().String()),
				zap.String("version_id", version.ID().String()),
				zap.Error(err),
			)
			return err
		}
		result = Result{Article: article, Version: version}
		return nil
	})
	if err == nil {
		log.Info(
			"article published",
			zap.String("stage", "publish_complete"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", articleID.String()),
		)
	}
	return result, err
}
