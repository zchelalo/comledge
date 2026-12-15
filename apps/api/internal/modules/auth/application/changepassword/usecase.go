package changepassword

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"go.uber.org/zap"
)

const (
	minPasswordLength = 12
	maxPasswordBytes  = 72
)

type UseCase struct {
	credentials  ports.PasswordStore
	sessions     ports.SessionRevoker
	audit        ports.AuditAppender
	transactions tx.Manager
	hasher       password.Hasher
	clock        clock.Clock
}

func New(
	credentials ports.PasswordStore,
	sessions ports.SessionRevoker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	hasher password.Hasher,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		credentials:  credentials,
		sessions:     sessions,
		audit:        audit,
		transactions: transactions,
		hasher:       hasher,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	accountID, err := domain.NewAccountID(cmd.AccountID)
	if err != nil {
		return err
	}
	if !validNewPassword(cmd.NewPassword) {
		log.Warn(
			"invalid new password",
			zap.String("stage", "validate_new_password"),
			zap.String("account_id", accountID.String()),
		)
		return ErrInvalidNewPassword
	}
	if cmd.NewPassword == cmd.CurrentPassword {
		log.Warn(
			"password unchanged",
			zap.String("stage", "validate_new_password"),
			zap.String("account_id", accountID.String()),
		)
		return ErrPasswordUnchanged
	}
	passwordHash, err := uc.hasher.Hash(ctx, cmd.NewPassword)
	if err != nil {
		log.Error(
			"failed to hash new password",
			zap.String("stage", "hash_password"),
			zap.String("account_id", accountID.String()),
			zap.Error(err),
		)
		return err
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		account, err := uc.credentials.ByIDForUpdate(ctx, accountID)
		if err != nil {
			return err
		}
		if err = uc.hasher.Compare(ctx, account.PasswordHash().String(), cmd.CurrentPassword); err != nil {
			return ErrInvalidCurrentPassword
		}
		if err = uc.credentials.UpdatePassword(ctx, accountID, passwordHash, now); err != nil {
			return err
		}
		if err = uc.sessions.RevokeAllForUser(ctx, accountID.UUID(), now); err != nil {
			return err
		}
		id := accountID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    accountID.UUID(),
			Action:     "user.password_changed",
			EntityType: "user",
			EntityID:   &id,
			CreatedAt:  now,
		})
	})
	if err != nil {
		if errors.Is(err, ErrInvalidCurrentPassword) {
			log.Warn(
				"invalid current password",
				zap.String("stage", "validate_current_password"),
				zap.String("account_id", accountID.String()),
			)
			return err
		}
		middleware.LogFailure(
			log,
			err,
			"failed to change password",
			zap.String("stage", "change_password"),
			zap.String("account_id", accountID.String()),
		)
		return err
	}
	log.Info(
		"password changed",
		zap.String("stage", "change_password_complete"),
		zap.String("account_id", accountID.String()),
	)
	return nil
}

func validNewPassword(value string) bool {
	if utf8.RuneCountInString(value) < minPasswordLength {
		return false
	}
	return len(value) <= maxPasswordBytes
}
