package updatelevel

import (
	"context"
	"encoding/json"
	"strings"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID     uuid.UUID
	LevelID     uuid.UUID
	Key         string
	Name        string
	Description string
	SortOrder   int
}

type levelSnapshot struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type UseCase struct {
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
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

	levelID, err := domain.NewArticleLevelID(cmd.LevelID)
	if err != nil {
		return err
	}

	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return err
	}
	key, err := domain.ValidateCatalogKey(cmd.Key)
	if err != nil {
		return apperror.Wrap(
			"article.UpdateLevel",
			apperror.InvalidArgument,
			"invalid_article_level_key",
			"article level key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.ValidateCatalogName(cmd.Name)
	if err != nil {
		return apperror.Wrap(
			"article.UpdateLevel",
			apperror.InvalidArgument,
			"invalid_article_level_name",
			"article level name is invalid",
			err,
		)
	}

	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		value, err := uc.catalog.ArticleLevelByIDForUpdate(ctx, levelID)
		if err != nil {
			return err
		}

		before, err := json.Marshal(snapshot(value))
		if err != nil {
			return err
		}

		value.Change(key, name, strings.TrimSpace(cmd.Description), cmd.SortOrder, now)
		if err := uc.catalog.UpdateArticleLevel(ctx, value); err != nil {
			return err
		}

		after, err := json.Marshal(snapshot(value))
		if err != nil {
			return err
		}

		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		entityID := levelID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article_level.updated",
			EntityType: "article_level",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to update article level",
			zap.String("stage", "update_article_level"),
			zap.String("article_level_id", levelID.String()),
			zap.Error(err),
		)
		return err
	}

	log.Info(
		"article level updated",
		zap.String("stage", "update_article_level_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_level_id", levelID.String()),
	)
	return nil
}

func snapshot(value domain.ArticleLevel) levelSnapshot {
	return levelSnapshot{
		Key:         value.Key(),
		Name:        value.Name(),
		Description: value.Description(),
		SortOrder:   value.SortOrder(),
	}
}
