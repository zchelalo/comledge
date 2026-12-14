package deletetype

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID uuid.UUID
	TypeID  uuid.UUID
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

	typeID, err := domain.NewArticleTypeID(cmd.TypeID)
	if err != nil {
		return err
	}

	if err := uc.authorizer.CheckGlobal(
		ctx,
		actor,
		permissions.ArticleTypeManage,
	); err != nil {
		return err
	}

	now := uc.clock.Now()

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		value, err := uc.catalog.ArticleTypeByIDForUpdate(ctx, typeID)
		if err != nil {
			return err
		}

		value.SoftDelete(now)
		if err := uc.catalog.UpdateArticleType(ctx, value); err != nil {
			return err
		}

		entityID := typeID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article_type.deleted",
			EntityType: "article_type",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to delete article type",
			zap.String("stage", "delete_article_type"),
			zap.String("article_type_id", typeID.String()),
		)
	}

	return err
}
