package jwt

import (
	"context"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
)

type Issuer struct {
	keys       *Keys
	clock      clock.Clock
	issuer     string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewIssuer(keys *Keys, clock clock.Clock, issuer string, accessTTL, refreshTTL time.Duration) *Issuer {
	return &Issuer{keys: keys, clock: clock, issuer: issuer, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

var _ ports.TokenIssuer = (*Issuer)(nil)

func (issuer *Issuer) IssueAccess(_ context.Context, accountID domain.AccountID) (string, error) {
	return issuer.issue(accountID, issuer.accessTTL, issuer.keys.AccessPrivate)
}

func (issuer *Issuer) IssueRefresh(_ context.Context, accountID domain.AccountID) (string, error) {
	return issuer.issue(accountID, issuer.refreshTTL, issuer.keys.RefreshPrivate)
}

func (issuer *Issuer) issue(accountID domain.AccountID, ttl time.Duration, key any) (string, error) {
	now := issuer.clock.Now()
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodRS256, claims{RegisteredClaims: jwtlib.RegisteredClaims{
		Issuer: issuer.issuer, Subject: accountID.String(), IssuedAt: jwtlib.NewNumericDate(now), ExpiresAt: jwtlib.NewNumericDate(now.Add(ttl)),
	}})
	return token.SignedString(key)
}
