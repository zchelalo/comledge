package setuserpermission

import (
	"context"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type auditMetadata struct {
	TargetType    string                 `json:"target_type"`
	TargetID      uuid.UUID              `json:"target_id"`
	PermissionID  uuid.UUID              `json:"permission_id"`
	PermissionKey string                 `json:"permission_key"`
	Effect        enums.PermissionEffect `json:"effect"`
}

type UseCase struct {
	articles             ports.ArticleStore
	catalog              ports.CatalogStore
	permissions          ports.PermissionStore
	permissionReferences ports.PermissionReferenceRepository
	userReferences       ports.UserReferenceRepository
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
	userReferences ports.UserReferenceRepository,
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
		userReferences:       userReferences,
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
	if !permissions.AllowsScope(key, permissions.ScopeArticle) {
		return apperror.ErrInvalidPermissionScope
	}
	if !cmd.Effect.Valid() {
		return apperror.ErrInvalidPermissionEffect.Because(domain.ErrInvalidPermissionEffect)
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
		if err := uc.authorizer.CheckVisibleArticle(
			ctx,
			actor,
			article,
			articleType,
			permissions.ArticleManagePermissions,
		); err != nil {
			return err
		}
		if err := uc.userReferences.Lock(ctx, userID); err != nil {
			return err
		}
		grant, err := domain.NewUserPermission(
			article.ID(),
			userID,
			permissionID,
			cmd.Effect,
			actor,
			now,
		)
		if err != nil {
			return err
		}
		changed, err := uc.permissions.SetUserPermission(ctx, grant)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		entityID := articleID.UUID()
		metadata, err := json.Marshal(
			auditMetadata{
				TargetType:    "user",
				TargetID:      cmd.UserID,
				PermissionID:  cmd.PermissionID,
				PermissionKey: key,
				Effect:        cmd.Effect,
			},
		)
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.user_permission_set",
			EntityType: "article",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to set article permission",
			zap.String("stage", "set_article_permission"),
		)
		return err
	}
	if !mutated {
		log.Debug("setuserpermission unchanged", zap.String("stage", "setuserpermission_noop"))
	} else {
		log.Info(
			"article permission set",
			zap.String("stage", "set_article_permission_complete"),
			zap.String("article_id", articleID.String()),
		)
	}
	return nil
}
