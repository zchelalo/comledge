package restore

import (
	"context"
	"errors"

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
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	users ports.UserStore,
	authorizer *authorize.Checker,
	superadminGuard *superadmin.Guard,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		users:        users,
		authorizer:   authorizer,
		superadmin:   superadminGuard,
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
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.superadmin.Lock(ctx); err != nil {
			return err
		}
		user, err := uc.users.ByIDForUpdateIncludingDeleted(ctx, target)
		if err != nil {
			return err
		}
		if !user.IsDeleted() {
			return nil
		}
		if _, err = uc.users.ByEmail(ctx, user.Email()); err == nil {
			return ports.ErrEmailTaken
		} else if !errors.Is(err, ports.ErrUserNotFound) {
			return err
		}
		isSuperadmin, err := uc.superadmin.IsDirect(ctx, target)
		if err != nil {
			return err
		}
		if isSuperadmin {
			if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
		}
		user.Restore(now)
		if err = uc.users.Update(ctx, user); err != nil {
			return err
		}
		mutated = true
		id := target.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.restored",
			EntityType: "user",
			EntityID:   &id,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to restore user",
			zap.String("stage", "restore_user"),
			zap.String("user_id", target.String()),
		)
		return err
	}
	if !mutated {
		log.Debug(
			"user restore was a no-op",
			zap.String("stage", "restore_user_noop"),
			zap.String("user_id", target.String()),
		)
		return nil
	}
	log.Info(
		"user restored",
		zap.String("stage", "restore_user_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("user_id", target.String()),
	)
	return nil
}
