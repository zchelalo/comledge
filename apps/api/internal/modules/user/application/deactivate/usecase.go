package deactivate

import (
	"context"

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

type UseCase struct {
	users        ports.UserStore
	authorizer   *authorize.Checker
	superadmin   *superadmin.Guard
	sessions     ports.SessionRevoker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	users ports.UserStore,
	authorizer *authorize.Checker,
	superadminGuard *superadmin.Guard,
	sessions ports.SessionRevoker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		users:        users,
		authorizer:   authorizer,
		superadmin:   superadminGuard,
		sessions:     sessions,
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
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	if actor == target {
		return ports.ErrCannotDeactivateSelf
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err = uc.superadmin.Lock(ctx); err != nil {
			return err
		}
		user, err := uc.users.ByIDForUpdate(ctx, target)
		if err != nil {
			return err
		}
		active, err := uc.superadmin.IsActive(ctx, target)
		if err != nil {
			return err
		}
		if active {
			if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
			if err = uc.superadmin.EnsureCanDeactivateLocked(ctx, target); err != nil {
				return err
			}
		}
		user.SoftDelete(now)
		if err = uc.users.Update(ctx, user); err != nil {
			return err
		}
		if err = uc.sessions.RevokeAllForUser(ctx, target.UUID(), now); err != nil {
			return err
		}
		id := target.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.deactivated",
			EntityType: "user",
			EntityID:   &id,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to deactivate user",
			zap.String("stage", "deactivate_user"),
			zap.String("actor_id", actor.String()),
			zap.String("user_id", target.String()),
		)
		return err
	}
	log.Info(
		"user deactivated",
		zap.String("stage", "deactivate_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("user_id", target.String()),
	)
	return nil
}
