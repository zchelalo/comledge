package verifyaccess

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

// Verifier validates an access token and confirms that its account can still
// authenticate. A soft-deleted account is treated as an invalid session so a
// still-valid access token cannot outlive deactivation. Access tokens carry the
// account credential version, so changing or rotating a password invalidates
// every previously issued access token immediately.
type Verifier struct {
	tokens      ports.TokenVerifier
	credentials ports.CredentialStore
}

func New(tokens ports.TokenVerifier, credentials ports.CredentialStore) *Verifier {
	return &Verifier{tokens: tokens, credentials: credentials}
}

var _ ports.TokenVerifier = (*Verifier)(nil)

func (verifier *Verifier) VerifyAccess(ctx context.Context, raw string) (ports.AccessClaims, error) {
	claims, err := verifier.tokens.VerifyAccess(ctx, raw)
	if err != nil {
		return ports.AccessClaims{}, err
	}
	account, err := verifier.credentials.ByID(ctx, claims.SubjectID)
	if errors.Is(err, ports.ErrAccountNotFound) {
		return ports.AccessClaims{}, ports.ErrAccountNotFound
	}
	if err != nil {
		return ports.AccessClaims{}, apperror.Wrap(
			"auth.VerifyAccess",
			apperror.Unavailable,
			"session_validation_unavailable",
			"session validation is temporarily unavailable",
			err,
		)
	}
	if !account.CanAuthenticate() {
		return ports.AccessClaims{}, ports.ErrAccountNotFound
	}
	if claims.CredentialVersion != account.CredentialVersion() {
		return ports.AccessClaims{}, ports.ErrAccountNotFound
	}
	return claims, nil
}
