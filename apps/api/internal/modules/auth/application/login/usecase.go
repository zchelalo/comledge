package login

import (
	"context"
	"errors"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/tokenhash"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/observability"
	"go.uber.org/zap"
)

type UseCase struct {
	credentials ports.CredentialStore
	hasher      password.Hasher
	issuer      ports.TokenIssuer
	refreshes   ports.RefreshTokenStore
	ids         idgen.Generator
	clock       clock.Clock
	refreshTTL  time.Duration
}

func New(
	credentials ports.CredentialStore,
	hasher password.Hasher,
	issuer ports.TokenIssuer,
	refreshes ports.RefreshTokenStore,
	ids idgen.Generator,
	clock clock.Clock,
	refreshTTL time.Duration,
) *UseCase {
	return &UseCase{
		credentials: credentials,
		hasher:      hasher,
		issuer:      issuer,
		refreshes:   refreshes,
		ids:         ids,
		clock:       clock,
		refreshTTL:  refreshTTL,
	}
}

type Result struct {
	AccountID    domain.AccountID
	AccessToken  string
	RefreshToken string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)

	email, err := domain.NewEmail(cmd.Email)
	if err != nil {
		log.Warn("invalid credentials", zap.String("stage", "validate_input"))
		return Result{}, ErrInvalidCredentials
	}

	account, err := uc.credentials.ByEmail(ctx, email)
	if errors.Is(err, ports.ErrAccountNotFound) || (err == nil && !account.CanAuthenticate()) {
		log.Warn("invalid credentials", zap.String("stage", "retrieve_credential"))
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		log.Error(
			"failed to retrieve credentials",
			zap.String("stage", "retrieve_credential"),
			zap.Error(err),
		)
		return Result{}, err
	}

	if err = uc.hasher.Compare(ctx, account.PasswordHash().String(), cmd.Password); err != nil {
		log.Warn(
			"invalid credentials",
			zap.String("stage", "compare_password"),
			zap.String("account_id", account.ID().String()),
		)
		return Result{}, ErrInvalidCredentials
	}

	access, err := uc.issuer.IssueAccess(ctx, account.ID())
	if err != nil {
		log.Error(
			"failed to issue access token",
			zap.String("stage", "issue_access_token"),
			zap.String("account_id", account.ID().String()),
			zap.Error(err),
		)
		return Result{}, err
	}

	refresh, err := uc.issuer.IssueRefresh(ctx, account.ID())
	if err != nil {
		log.Error(
			"failed to issue refresh token",
			zap.String("stage", "issue_refresh_token"),
			zap.String("account_id", account.ID().String()),
			zap.Error(err),
		)
		return Result{}, err
	}

	refreshID, err := domain.NewRefreshTokenID(uc.ids.NewUUID())
	if err != nil {
		log.Error(
			"failed to generate refresh token id",
			zap.String("stage", "generate_refresh_token_id"),
			zap.Error(err),
		)
		return Result{}, err
	}
	hash, err := domain.NewTokenHash(tokenhash.Sum(refresh))
	if err != nil {
		log.Error(
			"failed to hash refresh token",
			zap.String("stage", "hash_refresh_token"),
			zap.Error(err),
		)
		return Result{}, err
	}
	now := uc.clock.Now()
	stored := domain.NewRefreshToken(refreshID, account.ID(), hash, now.Add(uc.refreshTTL), now)
	if err = uc.refreshes.Create(ctx, stored); err != nil {
		log.Error(
			"failed to persist refresh token",
			zap.String("stage", "persist_refresh_token"),
			zap.String("account_id", account.ID().String()),
			zap.Error(err),
		)
		return Result{}, err
	}

	log.Info(
		"login succeeded",
		zap.String("stage", "login_complete"),
		zap.String("account_id", account.ID().String()),
		zap.String("access_token_fp", observability.TokenFingerprint(access)),
		zap.String("refresh_token_fp", observability.TokenFingerprint(refresh)),
	)
	return Result{AccountID: account.ID(), AccessToken: access, RefreshToken: refresh}, nil
}
