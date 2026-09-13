package logout

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/tokenhash"
	"github.com/zchelalo/comledge/apps/api/internal/shared/observability"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"go.uber.org/zap"
)

type UseCase struct {
	refreshes    ports.RefreshTokenStore
	clock        clock.Clock
	transactions tx.Manager
}

func New(
	refreshes ports.RefreshTokenStore,
	clock clock.Clock,
	transactions tx.Manager,
) *UseCase {
	return &UseCase{
		refreshes:    refreshes,
		clock:        clock,
		transactions: transactions,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	if cmd.RefreshToken == "" {
		log.Warn("missing refresh token", zap.String("stage", "validate_input"))
		return ErrMissingRefreshToken
	}

	fingerprint := observability.TokenFingerprint(cmd.RefreshToken)
	hash, err := domain.NewTokenHash(tokenhash.Sum(cmd.RefreshToken))
	if err != nil {
		log.Error(
			"failed to hash refresh token",
			zap.String("stage", "hash_refresh_token"),
			zap.String("refresh_token_fp", fingerprint),
			zap.Error(err),
		)
		return err
	}
	now := uc.clock.Now()
	accountID := ""
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		token, err := uc.refreshes.ByHashForUpdate(ctx, hash)
		if errors.Is(err, ports.ErrRefreshTokenNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if token.IsRevoked() || token.IsExpired(now) {
			return nil
		}
		accountID = token.AccountID().String()
		if err = token.Revoke(now); err != nil {
			return err
		}
		return uc.refreshes.Update(ctx, token)
	})
	if err != nil {
		log.Error(
			"failed to revoke refresh token",
			zap.String("stage", "revoke_refresh_token"),
			zap.String("refresh_token_fp", fingerprint),
			zap.Error(err),
		)
		return err
	}
	log.Info(
		"logout succeeded",
		zap.String("stage", "logout_complete"),
		zap.String("account_id", accountID),
		zap.String("refresh_token_fp", fingerprint),
	)
	return nil
}
