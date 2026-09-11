package grant

import (
	"context"
	"encoding/json"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"uuid"
)

type UseCase struct {
	grants          ports.GrantStore
	rolePermissions ports.RolePermissionStore
	users           ports.UserStore
	roles           ports.RoleStore
	permissions     ports.PermissionStore
	authorizer      *authorize.Checker
	superadmin      *superadmin.Guard
	clock           clock.Clock
	audit           ports.AuditAppender
	transactions    tx.Manager
}

func New(grants ports.GrantStore, rolePermissions ports.RolePermissionStore, users ports.UserStore, roles ports.RoleStore, permissionStore ports.PermissionStore, authorizer *authorize.Checker, superadminGuard *superadmin.Guard, audit ports.AuditAppender, transactions tx.Manager, clock clock.Clock) *UseCase {
	return &UseCase{grants: grants, rolePermissions: rolePermissions, users: users, roles: roles, permissions: permissionStore, authorizer: authorizer, superadmin: superadminGuard, audit: audit, transactions: transactions, clock: clock}
}

func (uc *UseCase) AssignRole(ctx context.Context, cmd RoleCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "user.manage"); err != nil {
		return err
	}
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	metadata, err := json.Marshal(map[string]uuid.UUID{"role_id": roleID.UUID()})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "user.role_assigned", EntityType: "user", EntityID: ptrUUID(userID.UUID()), Metadata: metadata, CreatedAt: now}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		if _, err := uc.users.ByIDForUpdate(ctx, userID); err != nil {
			return false, err
		}
		if _, err := uc.roles.ByIDForUpdate(ctx, roleID); err != nil {
			return false, err
		}
		return uc.grants.AssignRole(ctx, domain.NewUserRole(userID, roleID, actor, now))
	})
}

func (uc *UseCase) RemoveRole(ctx context.Context, cmd RoleCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "user.manage"); err != nil {
		return err
	}
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]uuid.UUID{"role_id": roleID.UUID()})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "user.role_removed", EntityType: "user", EntityID: ptrUUID(userID.UUID()), Metadata: metadata, CreatedAt: uc.clock.Now()}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		return uc.grants.RemoveRole(ctx, userID, roleID)
	})
}

func (uc *UseCase) SetPermission(ctx context.Context, cmd PermissionCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "user.manage"); err != nil {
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
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	if permission.Key().String() == permissions.SystemAdmin {
		if cmd.Effect != enums.PermissionEffectAllow {
			return ports.ErrSystemAdminAllowOnly
		}
		if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
			return ports.ErrSystemAdminRequiresSuperadmin
		}
	}
	if !permissions.AllowsScope(permission.Key().String(), permissions.ScopeGlobalUser) {
		return apperror.ErrInvalidPermissionScope
	}
	now := uc.clock.Now()
	grant, err := domain.NewUserPermission(userID, permissionID, cmd.Effect, actor, now)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]interface{}{"permission_id": permissionID.UUID(), "permission_key": permission.Key().String(), "effect": cmd.Effect})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "user.permission_set", EntityType: "user", EntityID: ptrUUID(userID.UUID()), Metadata: metadata, CreatedAt: now}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		if permission.Key().String() == permissions.SystemAdmin {
			if err := uc.superadmin.Lock(ctx); err != nil {
				return false, err
			}
			if err := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return false, ports.ErrSystemAdminRequiresSuperadmin
			}
		}
		if _, err := uc.users.ByIDForUpdate(ctx, userID); err != nil {
			return false, err
		}
		return uc.grants.SetPermission(ctx, grant)
	})
}

func (uc *UseCase) SetRolePermission(ctx context.Context, cmd RolePermissionCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "role.manage"); err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return err
	}
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	if permission.Key().String() == permissions.SystemAdmin {
		return ports.ErrSystemAdminDirectOnly
	}
	if !permissions.AllowsScope(permission.Key().String(), permissions.ScopeGlobalRole) {
		return apperror.ErrInvalidPermissionScope
	}
	now := uc.clock.Now()
	grant, err := domain.NewRolePermission(roleID, permissionID, cmd.Effect, now)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]interface{}{"permission_id": permissionID.UUID(), "permission_key": permission.Key().String(), "effect": cmd.Effect})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "role.permission_set", EntityType: "role", EntityID: ptrUUID(roleID.UUID()), Metadata: metadata, CreatedAt: now}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		if _, err := uc.roles.ByIDForUpdate(ctx, roleID); err != nil {
			return false, err
		}
		return uc.rolePermissions.SetRolePermission(ctx, grant)
	})
}

func (uc *UseCase) RemovePermission(ctx context.Context, cmd PermissionCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "user.manage"); err != nil {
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
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	if permission.Key().String() == permissions.SystemAdmin {
		if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
			return ports.ErrSystemAdminRequiresSuperadmin
		}

	}
	metadata, err := json.Marshal(map[string]interface{}{"permission_id": permissionID.UUID(), "permission_key": permission.Key().String()})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "user.permission_removed", EntityType: "user", EntityID: ptrUUID(userID.UUID()), Metadata: metadata, CreatedAt: uc.clock.Now()}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		if permission.Key().String() == permissions.SystemAdmin {
			if err := uc.superadmin.Lock(ctx); err != nil {
				return false, err
			}
			if err := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return false, ports.ErrSystemAdminRequiresSuperadmin
			}
			if err := uc.superadmin.EnsureCanRevokeLocked(ctx, userID); err != nil {
				return false, err
			}
		}
		return uc.grants.RemovePermission(ctx, userID, permissionID)
	})
}

func (uc *UseCase) RemoveRolePermission(ctx context.Context, cmd RolePermissionCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "role.manage"); err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return err
	}
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]interface{}{"permission_id": permissionID.UUID(), "permission_key": permission.Key().String()})
	if err != nil {
		return err
	}
	event := ports.AuditEvent{ActorID: actor.UUID(), Action: "role.permission_removed", EntityType: "role", EntityID: ptrUUID(roleID.UUID()), Metadata: metadata, CreatedAt: uc.clock.Now()}
	return uc.mutate(ctx, event, func(ctx context.Context) (bool, error) {
		return uc.rolePermissions.RemoveRolePermission(ctx, roleID, permissionID)
	})
}

func (uc *UseCase) mutate(ctx context.Context, event ports.AuditEvent, mutation func(context.Context) (bool, error)) error {
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		changed, err := mutation(ctx)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		return uc.audit.Append(ctx, event)
	})
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
