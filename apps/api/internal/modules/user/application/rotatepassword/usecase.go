package rotatepassword

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type UseCase struct {
	users        ports.UserStore
	authorizer   *authorize.Checker
	superadmin   *superadmin.Guard
	sessions     ports.SessionRevoker
	audit        ports.AuditAppender
	transactions tx.Manager
	hasher       password.Hasher
	clock        clock.Clock
}

func New(
	users ports.UserStore,
	authorizer *authorize.Checker,
	superadminGuard *superadmin.Guard,
	sessions ports.SessionRevoker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	hasher password.Hasher,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		users:        users,
		authorizer:   authorizer,
		superadmin:   superadminGuard,
		sessions:     sessions,
		audit:        audit,
		transactions: transactions,
		hasher:       hasher,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (string, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return "", err
	}
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return "", err
	}
	if actor == target {
		return "", ports.ErrCannotRotateOwnPassword
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return "", err
	}
	plainText, err := password.Generate()
	if err != nil {
		return "", err
	}
	passwordHash, err := uc.hasher.Hash(ctx, plainText)
	if err != nil {
		return "", err
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.superadmin.Lock(ctx); err != nil {
			return err
		}
		if _, err := uc.users.ByIDForUpdateIncludingDeleted(ctx, target); err != nil {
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
		if err = uc.users.UpdatePassword(ctx, target, passwordHash, now); err != nil {
			return err
		}
		if err = uc.sessions.RevokeAllForUser(ctx, target.UUID(), now); err != nil {
			return err
		}
		id := target.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.password_rotated",
			EntityType: "user",
			EntityID:   &id,
			CreatedAt:  now,
		})
	})
	if err != nil {
		return "", err
	}
	return plainText, nil
}
