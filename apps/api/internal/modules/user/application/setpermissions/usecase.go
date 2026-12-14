package setpermissions

import (
	"context"
	"encoding/json"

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

var ErrInvalidBatch = apperror.New(
	apperror.InvalidArgument,
	"invalid_permission_batch",
	"grants must contain between 1 and 32 unique permissions",
)

type preparedGrant struct {
	grant    domain.UserPermission
	metadata json.RawMessage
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
	permissionStore ports.PermissionStore,
	authorizer *authorize.Checker,
	superadmin *superadmin.Guard,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		grants:       grants,
		users:        users,
		permissions:  permissionStore,
		authorizer:   authorizer,
		superadmin:   superadmin,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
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
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return err
	}

	now := uc.clock.Now()
	seen := make(map[domain.PermissionID]struct{}, len(cmd.Grants))
	prepared := make([]preparedGrant, 0, len(cmd.Grants))
	containsSystemAdmin := false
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
		if !permissions.AllowsScope(key, permissions.ScopeGlobalUser) {
			return apperror.ErrInvalidPermissionScope
		}
		if key == permissions.SystemAdmin {
			containsSystemAdmin = true
			if item.Effect != enums.PermissionEffectAllow {
				return ports.ErrSystemAdminAllowOnly
			}
		}
		grant, err := domain.NewUserPermission(userID, permissionID, item.Effect, actor, now)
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
	if containsSystemAdmin {
		if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
			return ports.ErrSystemAdminRequiresSuperadmin
		}
	}

	entityID := userID.UUID()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if containsSystemAdmin {
			if err := uc.superadmin.Lock(ctx); err != nil {
				return err
			}
			if err := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
		}
		if _, err := uc.users.ByIDForUpdateIncludingDeleted(ctx, userID); err != nil {
			return err
		}
		for _, item := range prepared {
			changed, err := uc.grants.SetPermission(ctx, item.grant)
			if err != nil {
				return err
			}
			if changed {
				mutated = true
				err = uc.audit.Append(
					ctx,
					ports.AuditEvent{
						ActorID:    actor.UUID(),
						Action:     "user.permission_set",
						EntityType: "user",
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
	if err != nil {
		middleware.LogFailure(
			middleware.LoggerFrom(ctx),
			err,
			"failed to set permission batch",
			zap.String("stage", "set_permission_batch"),
		)
		return err
	}
	if !mutated {
		middleware.LoggerFrom(ctx).Debug(
			"permission batch was a no-op",
			zap.String("stage", "set_permission_batch_noop"),
			zap.String("user_id", userID.String()),
		)
		return nil
	}
	middleware.LoggerFrom(ctx).Info(
		"permission batch applied",
		zap.String("stage", "set_permission_batch_complete"),
		zap.String("user_id", userID.String()),
	)
	return nil
}
