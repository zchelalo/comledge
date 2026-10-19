package refresh

import (
	"context"
	"errors"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/tokenhash"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/observability"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"go.uber.org/zap"
)

type UseCase struct {
	credentials  ports.RefreshAccountStore
	issuer       ports.TokenIssuer
	refreshes    ports.RefreshTokenStore
	ids          idgen.Generator
	clock        clock.Clock
	transactions tx.Manager
	refreshTTL   time.Duration
}

func New(
	credentials ports.RefreshAccountStore,
	issuer ports.TokenIssuer,
	refreshes ports.RefreshTokenStore,
	ids idgen.Generator,
	clock clock.Clock,
	transactions tx.Manager,
	refreshTTL time.Duration,
) *UseCase {
	return &UseCase{
		credentials:  credentials,
		issuer:       issuer,
		refreshes:    refreshes,
		ids:          ids,
		clock:        clock,
		transactions: transactions,
		refreshTTL:   refreshTTL,
	}
}

type Result struct {
	AccountID    domain.AccountID
	AccessToken  string
	RefreshToken string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	if cmd.RefreshToken == "" {
		log.Warn("invalid refresh token", zap.String("stage", "validate_input"))
		return Result{}, ErrInvalidRefreshToken
	}
	fingerprint := observability.TokenFingerprint(cmd.RefreshToken)
	hash, err := domain.NewTokenHash(tokenhash.Sum(cmd.RefreshToken))
	if err != nil {
		return Result{}, ErrInvalidRefreshToken
	}
	now := uc.clock.Now()
	var result Result
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		// The account row is locked before the refresh token row so this flow
		// serializes with self-service password changes and with login, which
		// also lock the account before touching refresh tokens.
		identified, err := uc.refreshes.ByHash(ctx, hash)
		if errors.Is(err, ports.ErrRefreshTokenNotFound) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		if !identified.IsUsable(now) {
			return ErrInvalidRefreshToken
		}
		account, err := uc.credentials.ByIDForUpdate(ctx, identified.AccountID())
		if errors.Is(err, ports.ErrAccountNotFound) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		if !account.CanAuthenticate() {
			return ErrInvalidRefreshToken
		}
		token, err := uc.refreshes.ByHashForUpdate(ctx, hash)
		if errors.Is(err, ports.ErrRefreshTokenNotFound) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		if !token.IsUsable(now) || token.AccountID() != account.ID() {
			return ErrInvalidRefreshToken
		}
		access, err := uc.issuer.IssueAccess(ctx, account.ID(), account.CredentialVersion())
		if err != nil {
			return err
		}
		refresh, err := uc.issuer.IssueRefresh(ctx, account.ID())
		if err != nil {
			return err
		}
		if err := token.Revoke(now); err != nil {
			return err
		}
		if err := uc.refreshes.Update(ctx, token); err != nil {
			return err
		}
		id, err := domain.NewRefreshTokenID(uc.ids.NewUUID())
		if err != nil {
			return err
		}
		newHash, err := domain.NewTokenHash(tokenhash.Sum(refresh))
		if err != nil {
			return err
		}
		stored := domain.NewRefreshToken(id, account.ID(), newHash, now.Add(uc.refreshTTL), now)
		if err := uc.refreshes.Create(ctx, stored); err != nil {
			return err
		}
		result = Result{AccountID: account.ID(), AccessToken: access, RefreshToken: refresh}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrInvalidRefreshToken) {
			log.Warn(
				"refresh rejected",
				zap.String("stage", "refresh_token"),
				zap.String("refresh_token_fp", fingerprint),
			)
		} else {
			log.Error(
				"refresh failed",
				zap.String("stage", "refresh_token"),
				zap.String("refresh_token_fp", fingerprint),
				zap.Error(err),
			)
		}
		return Result{}, err
	}
	log.Info(
		"token refreshed",
		zap.String("stage", "refresh_complete"),
		zap.String("account_id", result.AccountID.String()),
		zap.String("access_token_fp", observability.TokenFingerprint(result.AccessToken)),
		zap.String("refresh_token_fp", fingerprint),
	)
	return result, nil
}
