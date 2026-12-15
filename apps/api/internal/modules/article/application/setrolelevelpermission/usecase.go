package setrolelevelpermission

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
	Scope         string                 `json:"scope"`
	ScopeID       uuid.UUID              `json:"scope_id"`
	PermissionID  uuid.UUID              `json:"permission_id"`
	PermissionKey string                 `json:"permission_key"`
	Effect        enums.PermissionEffect `json:"effect"`
}

type UseCase struct {
	store        ports.ScopedPermissionStore
	refs         ports.PermissionReferenceRepository
	roles        ports.RoleReferenceRepository
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	store ports.ScopedPermissionStore,
	refs ports.PermissionReferenceRepository,
	roles ports.RoleReferenceRepository,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		store:        store,
		refs:         refs,
		roles:        roles,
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
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return err
	}
	key, err := uc.refs.KeyByID(ctx, permissionID)
	if err != nil {
		return err
	}
	if !permissions.AllowsScope(key, permissions.ScopeArticleLevel) || key == permissions.SystemAdmin {
		return apperror.ErrInvalidPermissionScope
	}

	effect := cmd.Effect
	if !effect.Valid() {
		return apperror.ErrInvalidPermissionEffect.Because(domain.ErrInvalidPermissionEffect)
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	scopeID, err := domain.NewArticleLevelID(cmd.LevelID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	mutated := false
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, err := uc.catalog.ArticleLevelByIDForUpdate(ctx, scopeID); err != nil {
			return err
		}

		if err := uc.roles.Lock(ctx, roleID); err != nil {
			return err
		}
		grant, err := domain.NewRoleLevelPermission(roleID, scopeID, permissionID, cmd.Effect, actor, now)
		if err != nil {
			return err
		}
		changed, err := uc.store.SetRoleLevelPermission(ctx, grant)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		metadata, err := json.Marshal(
			auditMetadata{
				TargetType:    "role",
				TargetID:      cmd.RoleID,
				Scope:         "level",
				ScopeID:       cmd.LevelID,
				PermissionID:  cmd.PermissionID,
				PermissionKey: key,
				Effect:        cmd.Effect,
			},
		)
		if err != nil {
			return err
		}
		entityID := cmd.LevelID
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "article.level_permission_set",
			EntityType: "article_level",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to set role level permission",
			zap.String("stage", "set_role_level_permission"),
			zap.Error(err),
		)
		return err
	}
	if mutated {
		log.Info("role level permission set", zap.String("stage", "set_role_level_permission_complete"))
	} else {
		log.Debug("role level permission unchanged", zap.String("stage", "set_role_level_permission_noop"))
	}
	return nil
}
