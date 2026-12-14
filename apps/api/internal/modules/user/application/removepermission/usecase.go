package removepermission

import (
	"context"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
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
	grants       ports.GrantStore
	permissions  ports.PermissionStore
	authorizer   *authorize.Checker
	superadmin   *superadmin.Guard
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	grants ports.GrantStore,
	permissions ports.PermissionStore,
	authorizer *authorize.Checker,
	superadmin *superadmin.Guard,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		grants:       grants,
		permissions:  permissions,
		authorizer:   authorizer,
		superadmin:   superadmin,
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
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return err
	}
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	key := permission.Key().String()
	if key == permissions.SystemAdmin {
		if err := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
			return ports.ErrSystemAdminRequiresSuperadmin
		}
	}
	now := uc.clock.Now()
	metadata, err := json.Marshal(auditMetadata{PermissionID: permissionID.UUID(), PermissionKey: key})
	if err != nil {
		return err
	}
	entityID := userID.UUID()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if key == permissions.SystemAdmin {
			if err := uc.superadmin.Lock(ctx); err != nil {
				return err
			}
			if err := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
			if err := uc.superadmin.EnsureCanRevokeLocked(ctx, userID); err != nil {
				return err
			}
		}
		changed, err := uc.grants.RemovePermission(ctx, userID, permissionID)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.permission_removed",
			EntityType: "user",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to remove permission",
			zap.String("stage", "remove_permission"),
		)
		return err
	}
	if !mutated {
		log.Debug("removepermission unchanged", zap.String("stage", "removepermission_noop"))
	} else {
		log.Info(
			"permission removed",
			zap.String("stage", "remove_permission_complete"),
			zap.String("user_id", userID.String()),
		)
	}
	return nil
}
