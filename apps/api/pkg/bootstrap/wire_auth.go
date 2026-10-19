package bootstrap

import (
	authhttp "github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/http/v1"
	authpg "github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/tokens/jwt"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/changepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/login"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/logout"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/refresh"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/verifyaccess"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
)

func wireAuth(deps dependencies, keys *jwt.Keys, cfg Config) (*authhttp.Handler, ports.TokenVerifier) {
	credentials := authpg.NewCredentialRepository(deps.db)
	refreshes := authpg.NewRefreshTokenRepository(deps.db)
	issuer := jwt.NewIssuer(keys, deps.clock, cfg.ServiceName, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	verifier := verifyaccess.New(jwt.NewVerifier(keys, cfg.ServiceName), credentials)
	hasher := password.NewBcryptHasher(12)
	audit := NewAuthAuditAppender(newAuditStore(deps), deps.ids)

	loginUC := login.New(
		credentials,
		hasher,
		issuer,
		refreshes,
		deps.ids,
		deps.clock,
		deps.transactions,
		cfg.RefreshTokenTTL,
	)
	refreshUC := refresh.New(
		credentials,
		issuer,
		refreshes,
		deps.ids,
		deps.clock,
		deps.transactions,
		cfg.RefreshTokenTTL,
	)
	logoutUC := logout.New(refreshes, deps.clock, deps.transactions)
	changePasswordUC := changepassword.New(
		credentials,
		refreshes,
		audit,
		deps.transactions,
		hasher,
		deps.clock,
	)
	handler := authhttp.NewHandler(
		loginUC,
		refreshUC,
		logoutUC,
		changePasswordUC,
		cfg.Environment == "production",
		cfg.AccessTokenTTL,
		cfg.RefreshTokenTTL,
	)
	return handler, verifier
}
