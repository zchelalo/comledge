package reassignowner

import (
	"context"
	"encoding/json"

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
	users        ports.UserReferenceRepository
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	users ports.UserReferenceRepository,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		catalog:      catalog,
		users:        users,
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
	ownerID, err := domain.NewUserID(cmd.OwnerID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	changed := false
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err := uc.authorizer.CheckVisibleArticle(
			ctx,
			actor,
			article,
			articleType,
			permissions.ArticleReassignOwner,
		); err != nil {
			return err
		}
		if err := uc.users.Lock(ctx, ownerID); err != nil {
			return err
		}
		if article.OwnerID() == ownerID {
			return nil
		}
		before, err := json.Marshal(map[string]string{"owner_id": article.OwnerID().String()})
		if err != nil {
			return err
		}
		article.ChangeOwner(ownerID, now)
		if err := uc.articles.Update(ctx, article); err != nil {
			return err
		}
		changed = true
		after, err := json.Marshal(map[string]string{"owner_id": ownerID.String()})
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		id := article.ID().UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.owner_reassigned",
			EntityType: "article",
			EntityID:   &id,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to reassign article owner",
			zap.String("stage", "reassign_owner"),
			zap.String("article_id", articleID.String()),
		)
		return err
	}
	if changed {
		log.Info(
			"article owner reassigned",
			zap.String("stage", "reassign_owner_complete"),
			zap.String("actor_id", actor.String()),
			zap.String("article_id", articleID.String()),
			zap.String("owner_id", ownerID.String()),
		)
	} else {
		log.Debug(
			"article owner already assigned",
			zap.String("stage", "reassign_owner_noop"),
			zap.String("article_id", articleID.String()),
			zap.String("owner_id", ownerID.String()),
		)
	}
	return nil
}
