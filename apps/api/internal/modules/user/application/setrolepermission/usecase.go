package setrolepermission

import (
	"context"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type auditMetadata struct {
	PermissionID  uuid.UUID              `json:"permission_id"`
	PermissionKey string                 `json:"permission_key"`
	Effect        enums.PermissionEffect `json:"effect"`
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
	permissions ports.PermissionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		rolePermissions: rolePermissions,
		roles:           roles,
		permissions:     permissions,
		authorizer:      authorizer,
		audit:           audit,
		transactions:    transactions,
		clock:           clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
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
	if err := uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return err
	}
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
	now := uc.clock.Now()
	grant, err := domain.NewRolePermission(roleID, permissionID, cmd.Effect, now)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(
		auditMetadata{PermissionID: permissionID.UUID(), PermissionKey: key, Effect: cmd.Effect},
	)
	if err != nil {
		return err
	}
	entityID := roleID.UUID()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, err := uc.roles.ByIDForUpdate(ctx, roleID); err != nil {
			return err
		}
		changed, err := uc.rolePermissions.SetRolePermission(ctx, grant)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "role.permission_set",
			EntityType: "role",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to set role permission",
			zap.String("stage", "set_role_permission"),
		)
		return err
	}
	if !mutated {
		log.Debug("setrolepermission unchanged", zap.String("stage", "setrolepermission_noop"))
	} else {
		log.Info(
			"role permission set",
			zap.String("stage", "set_role_permission_complete"),
			zap.String("role_id", roleID.String()),
		)
	}
	return nil
}
