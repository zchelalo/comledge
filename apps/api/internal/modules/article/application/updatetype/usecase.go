package updatetype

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
	ActorID                   uuid.UUID
	TypeID                    uuid.UUID
	Key                       string
	Name                      string
	Description               string
	OwnerCanEdit              bool
	OwnerCanManagePermissions bool
	RequiresPublication       bool
}

type typeSnapshot struct {
	Key                       string `json:"key"`
	Name                      string `json:"name"`
	Description               string `json:"description"`
	OwnerCanEdit              bool   `json:"owner_can_edit"`
	OwnerCanManagePermissions bool   `json:"owner_can_manage_permissions"`
	RequiresPublication       bool   `json:"requires_publication"`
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
	key, err := domain.ValidateCatalogKey(cmd.Key)
	if err != nil {
		return apperror.Wrap(
			"article.UpdateType",
			apperror.InvalidArgument,
			"invalid_article_type_key",
			"article type key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.ValidateCatalogName(cmd.Name)
	if err != nil {
		return apperror.Wrap(
			"article.UpdateType",
			apperror.InvalidArgument,
			"invalid_article_type_name",
			"article type name is invalid",
			err,
		)
	}

	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		value, err := uc.catalog.ArticleTypeByIDForUpdate(ctx, typeID)
		if err != nil {
			return err
		}

		before, err := json.Marshal(snapshot(value))
		if err != nil {
			return err
		}

		value.Change(
			key,
			name,
			strings.TrimSpace(cmd.Description),
			cmd.OwnerCanEdit,
			cmd.OwnerCanManagePermissions,
			cmd.RequiresPublication,
			now,
		)
		if err := uc.catalog.UpdateArticleType(ctx, value); err != nil {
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

		entityID := typeID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article_type.updated",
			EntityType: "article_type",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to update article type",
			zap.String("stage", "update_article_type"),
			zap.String("article_type_id", typeID.String()),
		)
		return err
	}

	log.Info(
		"article type updated",
		zap.String("stage", "update_article_type_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("article_type_id", typeID.String()),
	)
	return nil
}

func snapshotType(value domain.ArticleType) typeSnapshot {
	return typeSnapshot{
		Key:                       value.Key(),
		Name:                      value.Name(),
		Description:               value.Description(),
		OwnerCanEdit:              value.OwnerCanEdit(),
		OwnerCanManagePermissions: value.OwnerCanManagePermissions(),
		RequiresPublication:       value.RequiresPublication(),
	}
}

func snapshot(value domain.ArticleType) typeSnapshot {
	return snapshotType(value)
}
