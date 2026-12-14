package removerolepermission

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
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type auditMetadata struct {
	PermissionID  uuid.UUID `json:"permission_id"`
	PermissionKey string    `json:"permission_key"`
}

type UseCase struct {
	rolePermissions ports.RolePermissionStore
	permissions     ports.PermissionStore
	authorizer      *authorize.Checker
	audit           ports.AuditAppender
	transactions    tx.Manager
	clock           clock.Clock
}

func New(
	rolePermissions ports.RolePermissionStore,
	permissions ports.PermissionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		rolePermissions: rolePermissions,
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
	metadata, err := json.Marshal(auditMetadata{PermissionID: permissionID.UUID(), PermissionKey: key})
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	entityID := roleID.UUID()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		changed, err := uc.rolePermissions.RemoveRolePermission(ctx, roleID, permissionID)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "role.permission_removed",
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
			"failed to remove role permission",
			zap.String("stage", "remove_role_permission"),
		)
		return err
	}
	if !mutated {
		log.Debug("removerolepermission unchanged", zap.String("stage", "removerolepermission_noop"))
	} else {
		log.Info(
			"role permission removed",
			zap.String("stage", "remove_role_permission_complete"),
			zap.String("role_id", roleID.String()),
		)
	}
	return nil
}
