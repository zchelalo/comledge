package setpermission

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
	grants       ports.GrantStore
	users        ports.UserStore
	permissions  ports.PermissionStore
	authorizer   *authorize.Checker
	superadmin   *superadmin.Guard
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	grants ports.GrantStore,
	users ports.UserStore,
	permissions ports.PermissionStore,
	authorizer *authorize.Checker,
	superadmin *superadmin.Guard,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		grants:       grants,
		users:        users,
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
	if err := uc.authorizer.Check(
		ctx,
		actor,
		permissions.UserManage,
	); err != nil {
		return err
	}
	permission, err := uc.permissions.ByID(ctx, permissionID)
	if err != nil {
		return err
	}
	key := permission.Key().String()
	if !permissions.AllowsScope(key, permissions.ScopeGlobalUser) {
		return apperror.ErrInvalidPermissionScope
	}
	if key == permissions.SystemAdmin && cmd.Effect != enums.PermissionEffectAllow {
		return ports.ErrSystemAdminAllowOnly
	}
	if key == permissions.SystemAdmin {
		if err := uc.authorizer.Check(
			ctx,
			actor,
			permissions.SystemAdmin,
		); err != nil {
			return ports.ErrSystemAdminRequiresSuperadmin
		}
	}
	now := uc.clock.Now()
	grant, err := domain.NewUserPermission(
		userID,
		permissionID,
		cmd.Effect,
		actor,
		now,
	)
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(
		auditMetadata{
			PermissionID:  permissionID.UUID(),
			PermissionKey: key,
			Effect:        cmd.Effect,
		},
	)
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
			if err := uc.authorizer.Check(
				ctx,
				actor,
				permissions.SystemAdmin,
			); err != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
		}
		if _, err := uc.users.ByIDForUpdateIncludingDeleted(ctx, userID); err != nil {
			return err
		}
		changed, err := uc.grants.SetPermission(ctx, grant)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.permission_set",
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
			"failed to set permission",
			zap.String("stage", "set_permission"),
			zap.String("user_id", userID.String()),
		)
		return err
	}
	if !mutated {
		log.Debug("setpermission unchanged", zap.String("stage", "setpermission_noop"))
	} else {
		log.Info(
			"permission set",
			zap.String("stage", "set_permission_complete"),
			zap.String("user_id", userID.String()),
		)
	}
	return nil
}
