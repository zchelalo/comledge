package jwt

import (
	"context"
	"errors"
	"time"
	"uuid"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
)

var errInvalidAccessToken = errors.New("invalid access token")

type Verifier struct {
	keys   *Keys
	issuer string
}

func NewVerifier(keys *Keys, issuer string) *Verifier {
	return &Verifier{keys: keys, issuer: issuer}
}

var _ ports.TokenVerifier = (*Verifier)(nil)

func (verifier *Verifier) VerifyAccess(_ context.Context, raw string) (ports.AccessClaims, error) {
	parsed, err := jwtlib.ParseWithClaims(raw, &claims{}, func(token *jwtlib.Token) (any, error) {
		if token.Method != jwtlib.SigningMethodRS256 {
			return nil, errInvalidAccessToken
		}
		return verifier.keys.AccessPublic, nil
	}, jwtlib.WithValidMethods([]string{jwtlib.SigningMethodRS256.Alg()}), jwtlib.WithIssuer(verifier.issuer))
	if err != nil || !parsed.Valid {
		return ports.AccessClaims{}, errInvalidAccessToken
	}
	value, ok := parsed.Claims.(*claims)
	if !ok || value.Subject == "" || value.CredentialVersion < 0 {
		return ports.AccessClaims{}, errInvalidAccessToken
	}
	id, err := uuid.Parse(value.Subject)
	if err != nil {
		return ports.AccessClaims{}, errInvalidAccessToken
	}
	accountID, err := domain.NewAccountID(id)
	if err != nil {
		return ports.AccessClaims{}, errInvalidAccessToken
	}
	issuedAt, expiresAt := time.Time{}, time.Time{}
	if value.IssuedAt != nil {
		issuedAt = value.IssuedAt.Time
	}
	if value.ExpiresAt != nil {
		expiresAt = value.ExpiresAt.Time
	}
	return ports.AccessClaims{
		SubjectID:         accountID,
		CredentialVersion: value.CredentialVersion,
		IssuedAt:          issuedAt,
		ExpiresAt:         expiresAt,
	}, nil
}
