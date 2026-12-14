package deleteexternallink

import (
	"context"
	"encoding/json"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles     ports.ArticleStore
	links        ports.ExternalLinkStore
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	links ports.ExternalLinkStore,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		links:        links,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (useCase *UseCase) Execute(ctx context.Context, command Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return err
	}
	articleID, err := domain.NewArticleID(command.ArticleID)
	if err != nil {
		return err
	}
	linkID, err := domain.NewArticleExternalLinkID(command.LinkID)
	if err != nil {
		return err
	}
	now := useCase.clock.Now().UTC()
	changed := false
	err = useCase.transactions.Within(ctx, func(ctx context.Context) error {
		_, authorizationErr := filecommon.AuthorizeArticle(
			ctx,
			useCase.articles,
			useCase.catalog,
			useCase.authorizer,
			actor,
			articleID,
			permissions.ArticleEdit,
			true,
		)
		if authorizationErr != nil {
			return authorizationErr
		}
		link, err := useCase.links.ByIDForUpdate(ctx, linkID)
		if err != nil {
			return err
		}
		if link.ArticleID() != articleID || link.DeletedAt() != nil {
			return ports.ErrArticleExternalLinkNotFound
		}
		if !link.SoftDelete(now) {
			return nil
		}
		changed = true
		if err = useCase.links.Update(ctx, link); err != nil {
			return err
		}
		metadata, _ := json.Marshal(map[string]any{
			"link_id": link.ID().UUID(),
			"label":   link.Label(),
			"url":     link.URL(),
		})
		entityID := articleID.UUID()
		return useCase.audit.Append(
			ctx,
			ports.AuditEvent{
				ActorID:    actor,
				Action:     "article.external_link_deleted",
				EntityType: "article",
				EntityID:   &entityID,
				Metadata:   metadata,
				CreatedAt:  now,
			},
		)
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to delete article external link",
			zap.String("stage", "delete_link"),
			zap.String("article_id", articleID.String()),
			zap.String("link_id", linkID.String()),
		)
		return err
	}
	if changed {
		log.Info(
			"article external link deleted",
			zap.String("article_id", articleID.String()),
			zap.String("link_id", linkID.String()),
		)
	} else {
		log.Debug(
			"article external link delete was a no-op",
			zap.String("stage", "delete_link_noop"),
			zap.String("link_id", linkID.String()),
		)
	}
	return nil
}
