package delete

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
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err := uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleDelete); err != nil {
			return err
		}
		if article.DeletedAt() != nil {
			return nil
		}
		article.SoftDelete(now)
		if err := uc.articles.Update(ctx, article); err != nil {
			return err
		}
		id := article.ID().UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.deleted",
			EntityType: "article",
			EntityID:   &id,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to delete article",
			zap.String("stage", "delete_article"),
			zap.String("article_id", articleID.String()),
			zap.Error(err),
		)
	}
	return err
}
