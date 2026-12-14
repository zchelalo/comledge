package createtype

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
	ActorID                   uuid.UUID
	Key                       string
	Name                      string
	Description               string
	OwnerCanEdit              bool
	OwnerCanManagePermissions bool
	RequiresPublication       bool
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

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.ArticleType, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleType{}, err
	}

	if err := uc.authorizer.CheckGlobal(
		ctx,
		actor,
		permissions.ArticleTypeManage,
	); err != nil {
		return domain.ArticleType{}, err
	}

	id, err := domain.NewArticleTypeID(uc.ids.NewUUID())
	if err != nil {
		return domain.ArticleType{}, err
	}
	key, err := domain.ValidateCatalogKey(cmd.Key)
	if err != nil {
		return domain.ArticleType{}, apperror.Wrap(
			"article.CreateType",
			apperror.InvalidArgument,
			"invalid_article_type_key",
			"article type key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.ValidateCatalogName(cmd.Name)
	if err != nil {
		return domain.ArticleType{}, apperror.Wrap(
			"article.CreateType",
			apperror.InvalidArgument,
			"invalid_article_type_name",
			"article type name is invalid",
			err,
		)
	}

	now := uc.clock.Now()
	value := domain.NewArticleType(
		id,
		key,
		name,
		strings.TrimSpace(cmd.Description),
		cmd.OwnerCanEdit,
		cmd.OwnerCanManagePermissions,
		cmd.RequiresPublication,
		now,
	)

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.catalog.CreateArticleType(ctx, value); err != nil {
			return err
		}

		entityID := id.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article_type.created",
			EntityType: "article_type",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create article type",
			zap.String("stage", "create_article_type"),
		)
		return domain.ArticleType{}, err
	}

	log.Info(
		"article type created",
		zap.String("stage", "create_article_type_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_type_id", id.String()),
	)
	return value, nil
}
