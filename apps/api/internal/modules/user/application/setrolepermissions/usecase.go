package setrolepermissions

import (
	"context"
	"encoding/json"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrInvalidBatch = apperror.New(
	apperror.InvalidArgument,
	"invalid_permission_batch",
	"grants must contain between 1 and 32 unique permissions",
)

type preparedGrant struct {
	grant    domain.RolePermission
	metadata json.RawMessage
}

type UseCase struct {
	rolePermissions ports.RolePermissionStore
	roles           ports.RoleStore
	permissions     ports.PermissionStore
	authorizer      *authorize.Checker
	audit           ports.AuditAppender
	transactions    tx.Manager
	clock           clock.Clock
}

func New(
	rolePermissions ports.RolePermissionStore,
	roles ports.RoleStore,
	permissionStore ports.PermissionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		rolePermissions: rolePermissions,
		roles:           roles,
		permissions:     permissionStore,
		authorizer:      authorizer,
		audit:           audit,
		transactions:    transactions,
		clock:           clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	if len(cmd.Grants) == 0 || len(cmd.Grants) > MaxGrants {
		return ErrInvalidBatch
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return err
	}

	now := uc.clock.Now()
	seen := make(map[domain.PermissionID]struct{}, len(cmd.Grants))
	prepared := make([]preparedGrant, 0, len(cmd.Grants))
	for _, item := range cmd.Grants {
		permissionID, err := domain.NewPermissionID(item.PermissionID)
		if err != nil || !item.Effect.Valid() {
			return ErrInvalidBatch
		}
		if _, exists := seen[permissionID]; exists {
			return ErrInvalidBatch
		}
		seen[permissionID] = struct{}{}
		permission, err := uc.permissions.ByID(ctx, permissionID)
		if err != nil {
			return err
		}
		key := permission.Key().String()
		if key == permissions.SystemAdmin {
			return ports.ErrSystemAdminDirectOnly
		}
		if !permissions.AllowsScope(key, permissions.ScopeGlobalRole) {
			return apperror.ErrInvalidPermissionScope
		}
		grant, err := domain.NewRolePermission(roleID, permissionID, item.Effect, now)
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(
			map[string]any{"permission_id": permissionID.UUID(), "permission_key": key, "effect": item.Effect},
		)
		if err != nil {
			return err
		}
		prepared = append(prepared, preparedGrant{grant: grant, metadata: metadata})
	}

	entityID := roleID.UUID()
	mutated := false
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, err := uc.roles.ByIDForUpdate(ctx, roleID); err != nil {
			return err
		}
		for _, item := range prepared {
			changed, err := uc.rolePermissions.SetRolePermission(ctx, item.grant)
			if err != nil {
				return err
			}
			if changed {
				mutated = true
				err = uc.audit.Append(
					ctx,
					ports.AuditEvent{
						ActorID:    actor.UUID(),
						Action:     "role.permission_set",
						EntityType: "role",
						EntityID:   &entityID,
						Metadata:   item.metadata,
						CreatedAt:  now,
					},
				)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	log := middleware.LoggerFrom(ctx)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to set role permission batch",
			zap.String("stage", "set_role_permissions"),
			zap.String("role_id", roleID.String()),
		)
		return err
	}
	if !mutated {
		log.Debug(
			"role permission batch was a no-op",
			zap.String("stage", "set_role_permissions_noop"),
			zap.String("role_id", roleID.String()),
		)
		return nil
	}
	log.Info(
		"role permission batch applied",
		zap.String("stage", "set_role_permissions_complete"),
		zap.String("role_id", roleID.String()),
	)
	return nil
}
