package removeuserpermission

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
	articles             ports.ArticleStore
	catalog              ports.CatalogStore
	permissions          ports.PermissionStore
	permissionReferences ports.PermissionReferenceRepository
	authorizer           *authorize.Checker
	clock                clock.Clock
	audit                ports.AuditAppender
	transactions         tx.Manager
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	permissions ports.PermissionStore,
	permissionReferences ports.PermissionReferenceRepository,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:             articles,
		catalog:              catalog,
		permissions:          permissions,
		permissionReferences: permissionReferences,
		authorizer:           authorizer,
		audit:                audit,
		transactions:         transactions,
		clock:                clock,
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
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return err
	}
	key, err := uc.permissionReferences.KeyByID(ctx, permissionID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err := uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleManagePermissions); err != nil {
			return err
		}
		changed, err := uc.permissions.RemoveUserPermission(ctx, article.ID(), userID, permissionID)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		entityID := articleID.UUID()
		metadata, err := json.Marshal(
			map[string]any{
				"target_type":    "user",
				"target_id":      cmd.UserID,
				"permission_id":  cmd.PermissionID,
				"permission_key": key,
			},
		)
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.user_permission_removed",
			EntityType: "article",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to remove article permission",
			zap.String("stage", "remove_article_permission"),
			zap.Error(err),
		)
		return err
	}
	if !mutated {
		log.Debug("removeuserpermission unchanged", zap.String("stage", "removeuserpermission_noop"))
	} else {
		log.Info(
			"article permission remove",
			zap.String("stage", "remove_article_permission_complete"),
			zap.String("article_id", articleID.String()),
		)
	}
	return nil
}
