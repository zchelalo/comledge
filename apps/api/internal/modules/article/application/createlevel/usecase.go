package createlevel

import (
	"context"
	"strings"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID     uuid.UUID
	Key         string
	Name        string
	Description string
	SortOrder   int
}

type UseCase struct {
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.ArticleLevel, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleLevel{}, err
	}

	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return domain.ArticleLevel{}, err
	}

	id, err := domain.NewArticleLevelID(uc.ids.NewUUID())
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	key, err := domain.ValidateCatalogKey(cmd.Key)
	if err != nil {
		return domain.ArticleLevel{}, apperror.Wrap(
			"article.CreateLevel",
			apperror.InvalidArgument,
			"invalid_article_level_key",
			"article level key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.ValidateCatalogName(cmd.Name)
	if err != nil {
		return domain.ArticleLevel{}, apperror.Wrap(
			"article.CreateLevel",
			apperror.InvalidArgument,
			"invalid_article_level_name",
			"article level name is invalid",
			err,
		)
	}

	now := uc.clock.Now()
	value := domain.NewArticleLevel(id, key, name, strings.TrimSpace(cmd.Description), cmd.SortOrder, now)

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.catalog.CreateArticleLevel(ctx, value); err != nil {
			return err
		}

		entityID := id.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article_level.created",
			EntityType: "article_level",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to create article level",
			zap.String("stage", "create_article_level"),
			zap.Error(err),
		)
		return domain.ArticleLevel{}, err
	}

	log.Info(
		"article level created",
		zap.String("stage", "create_article_level_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_level_id", id.String()),
	)
	return value, nil
}
