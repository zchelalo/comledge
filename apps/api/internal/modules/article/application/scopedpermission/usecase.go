package scopedpermission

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

type UseCase struct {
	store      ports.ScopedPermissionStore
	refs       ports.PermissionReferenceRepository
	users      ports.UserReferenceRepository
	roles      ports.RoleReferenceRepository
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
	audit      ports.AuditAppender
	tx         tx.Manager
	clock      clock.Clock
}

type auditMetadata struct {
	TargetType    string                  `json:"target_type"`
	TargetID      uuid.UUID               `json:"target_id"`
	Scope         string                  `json:"scope"`
	ScopeID       uuid.UUID               `json:"scope_id"`
	PermissionID  uuid.UUID               `json:"permission_id"`
	PermissionKey string                  `json:"permission_key"`
	Effect        *enums.PermissionEffect `json:"effect,omitempty"`
}

func New(store ports.ScopedPermissionStore, refs ports.PermissionReferenceRepository, users ports.UserReferenceRepository, roles ports.RoleReferenceRepository, catalog ports.CatalogStore, authorizer *authorize.Checker, audit ports.AuditAppender, transactions tx.Manager, clock clock.Clock) *UseCase {
	return &UseCase{store: store, refs: refs, users: users, roles: roles, catalog: catalog, authorizer: authorizer, audit: audit, tx: transactions, clock: clock}
}

func (uc *UseCase) SetUserType(ctx context.Context, cmd Command) error {
	return uc.set(ctx, cmd, "user", "type")
}
func (uc *UseCase) SetRoleType(ctx context.Context, cmd Command) error {
	return uc.set(ctx, cmd, "role", "type")
}
func (uc *UseCase) SetUserLevel(ctx context.Context, cmd Command) error {
	return uc.set(ctx, cmd, "user", "level")
}
func (uc *UseCase) SetRoleLevel(ctx context.Context, cmd Command) error {
	return uc.set(ctx, cmd, "role", "level")
}

func (uc *UseCase) RemoveUserType(ctx context.Context, cmd RemoveCommand) error {
	return uc.remove(ctx, cmd, "user", "type")
}

func (uc *UseCase) RemoveRoleType(ctx context.Context, cmd RemoveCommand) error {
	return uc.remove(ctx, cmd, "role", "type")
}

func (uc *UseCase) RemoveUserLevel(ctx context.Context, cmd RemoveCommand) error {
	return uc.remove(ctx, cmd, "user", "level")
}

func (uc *UseCase) RemoveRoleLevel(ctx context.Context, cmd RemoveCommand) error {
	return uc.remove(ctx, cmd, "role", "level")
}

func (uc *UseCase) set(ctx context.Context, cmd Command, target, scope string) error {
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
	permissionScope := permissions.ScopeArticleType
	manage := permissions.ArticleTypeManage
	if scope == "level" {
		permissionScope = permissions.ScopeArticleLevel
		manage = permissions.ArticleLevelManage
	}
	if !permissions.AllowsScope(key, permissionScope) {
		return apperror.ErrInvalidPermissionScope
	}
	if key == permissions.SystemAdmin {
		return apperror.ErrInvalidPermissionScope
	}
	if !cmd.Effect.Valid() {
		return domain.ErrInvalidPermissionEffect
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, manage); err != nil {
		return err
	}
	now := uc.clock.Now()
	effect := cmd.Effect
	metadata, err := json.Marshal(auditMetadata{TargetType: target, TargetID: choose(cmd.UserID, cmd.RoleID), Scope: scope, ScopeID: cmd.ScopeID, PermissionID: cmd.PermissionID, PermissionKey: key, Effect: &effect})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor, Action: "article." + scope + "_permission_set", EntityType: "article_" + scope, EntityID: ptr(cmd.ScopeID), Metadata: metadata, CreatedAt: now}
	mutated := false
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		if scope == "type" {
			id, err := domain.NewArticleTypeID(cmd.ScopeID)
			if err != nil {
				return err
			}
			if _, err = uc.catalog.ArticleTypeByIDForUpdate(ctx, id); err != nil {
				return err
			}
		} else {
			id, err := domain.NewArticleLevelID(cmd.ScopeID)
			if err != nil {
				return err
			}
			if _, err = uc.catalog.ArticleLevelByIDForUpdate(ctx, id); err != nil {
				return err
			}
		}
		var changed bool
		if target == "user" {
			id, err := domain.NewUserID(cmd.UserID)
			if err != nil {
				return err
			}
			if err = uc.users.Lock(ctx, id); err != nil {
				return err
			}
			var grant domain.ScopedPermission
			if scope == "type" {
				sid, err := domain.NewArticleTypeID(cmd.ScopeID)
				if err != nil {
					return err
				}
				grant, err = domain.NewUserTypePermission(id, sid, permissionID, cmd.Effect, actor, now)
				if err == nil {
					changed, err = uc.store.SetUserTypePermission(ctx, grant)
				}
			} else {
				sid, err := domain.NewArticleLevelID(cmd.ScopeID)
				if err != nil {
					return err
				}
				grant, err = domain.NewUserLevelPermission(id, sid, permissionID, cmd.Effect, actor, now)
				if err == nil {
					changed, err = uc.store.SetUserLevelPermission(ctx, grant)
				}
			}
			if err != nil {
				return err
			}
		} else {
			id, err := domain.NewRoleID(cmd.RoleID)
			if err != nil {
				return err
			}
			if err = uc.roles.Lock(ctx, id); err != nil {
				return err
			}
			var grant domain.ScopedPermission
			if scope == "type" {
				sid, err := domain.NewArticleTypeID(cmd.ScopeID)
				if err != nil {
					return err
				}
				grant, err = domain.NewRoleTypePermission(id, sid, permissionID, cmd.Effect, actor, now)
				if err == nil {
					changed, err = uc.store.SetRoleTypePermission(ctx, grant)
				}
			} else {
				sid, err := domain.NewArticleLevelID(cmd.ScopeID)
				if err != nil {
					return err
				}
				grant, err = domain.NewRoleLevelPermission(id, sid, permissionID, cmd.Effect, actor, now)
				if err == nil {
					changed, err = uc.store.SetRoleLevelPermission(ctx, grant)
				}
			}
			if err != nil {
				return err
			}
		}
		if err != nil || !changed {
			return err
		}
		mutated = true
		return uc.audit.Append(ctx, event)
	})
	if err != nil {
		log.Error("failed to set scoped permission", zap.String("stage", "set_scoped_permission"), zap.String("scope", scope), zap.String("target_type", target), zap.Error(err))
		return err
	}
	if mutated {
		log.Info("scoped permission set", zap.String("stage", "set_scoped_permission_complete"), zap.String("actor_id", actor.String()), zap.String("scope", scope), zap.String("target_type", target))
	} else {
		log.Debug("scoped permission already set", zap.String("stage", "set_scoped_permission_noop"), zap.String("scope", scope), zap.String("target_type", target))
	}
	return nil
}

func (uc *UseCase) remove(ctx context.Context, cmd RemoveCommand, target, scope string) error {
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
	permissionScope := permissions.ScopeArticleType
	manage := permissions.ArticleTypeManage
	if scope == "level" {
		permissionScope = permissions.ScopeArticleLevel
		manage = permissions.ArticleLevelManage
	}
	if !permissions.AllowsScope(key, permissionScope) {
		return apperror.ErrInvalidPermissionScope
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, manage); err != nil {
		return err
	}
	metadata, err := json.Marshal(auditMetadata{TargetType: target, TargetID: choose(cmd.UserID, cmd.RoleID), Scope: scope, ScopeID: cmd.ScopeID, PermissionID: cmd.PermissionID, PermissionKey: key})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor, Action: "article." + scope + "_permission_removed", EntityType: "article_" + scope, EntityID: ptr(cmd.ScopeID), Metadata: metadata, CreatedAt: uc.clock.Now()}
	mutated := false
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		var changed bool
		if target == "user" {
			id, err := domain.NewUserID(cmd.UserID)
			if err != nil {
				return err
			}
			if scope == "type" {
				sid, err := domain.NewArticleTypeID(cmd.ScopeID)
				if err != nil {
					return err
				}
				changed, err = uc.store.RemoveUserTypePermission(ctx, sid, id, permissionID)
			} else {
				sid, err := domain.NewArticleLevelID(cmd.ScopeID)
				if err != nil {
					return err
				}
				changed, err = uc.store.RemoveUserLevelPermission(ctx, sid, id, permissionID)
			}
			if err != nil {
				return err
			}
		} else {
			id, err := domain.NewRoleID(cmd.RoleID)
			if err != nil {
				return err
			}
			if scope == "type" {
				sid, err := domain.NewArticleTypeID(cmd.ScopeID)
				if err != nil {
					return err
				}
				changed, err = uc.store.RemoveRoleTypePermission(ctx, sid, id, permissionID)
			} else {
				sid, err := domain.NewArticleLevelID(cmd.ScopeID)
				if err != nil {
					return err
				}
				changed, err = uc.store.RemoveRoleLevelPermission(ctx, sid, id, permissionID)
			}
			if err != nil {
				return err
			}
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, event)
	})
	if err != nil {
		log.Error("failed to remove scoped permission", zap.String("stage", "remove_scoped_permission"), zap.String("scope", scope), zap.String("target_type", target), zap.Error(err))
		return err
	}
	if mutated {
		log.Info("scoped permission removed", zap.String("stage", "remove_scoped_permission_complete"), zap.String("actor_id", actor.String()), zap.String("scope", scope), zap.String("target_type", target))
	} else {
		log.Debug("scoped permission already removed", zap.String("stage", "remove_scoped_permission_noop"), zap.String("scope", scope), zap.String("target_type", target))
	}
	return nil
}

func choose(userID, roleID uuid.UUID) uuid.UUID {
	if userID != uuid.Nil() {
		return userID
	}
	return roleID
}
func ptr(value uuid.UUID) *uuid.UUID { return &value }
