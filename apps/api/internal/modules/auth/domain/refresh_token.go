package domain

import "time"

type RefreshToken struct {
	id        RefreshTokenID
	accountID AccountID
	tokenHash TokenHash
	expiresAt time.Time
	revokedAt *time.Time
	createdAt time.Time
}

func NewRefreshToken(
	id RefreshTokenID,
	accountID AccountID,
	tokenHash TokenHash,
	expiresAt, createdAt time.Time,
) RefreshToken {
	return RefreshToken{id: id, accountID: accountID, tokenHash: tokenHash, expiresAt: expiresAt, createdAt: createdAt}
}

func RehydrateRefreshToken(
	id RefreshTokenID,
	accountID AccountID,
	tokenHash TokenHash,
	expiresAt time.Time,
	revokedAt *time.Time,
	createdAt time.Time,
) RefreshToken {
	return RefreshToken{
		id:        id,
		accountID: accountID,
		tokenHash: tokenHash,
		expiresAt: expiresAt,
		revokedAt: revokedAt,
		createdAt: createdAt,
	}
}

func (token RefreshToken) ID() RefreshTokenID    { return token.id }
func (token RefreshToken) AccountID() AccountID  { return token.accountID }
func (token RefreshToken) TokenHash() TokenHash  { return token.tokenHash }
func (token RefreshToken) ExpiresAt() time.Time  { return token.expiresAt }
func (token RefreshToken) RevokedAt() *time.Time { return token.revokedAt }
func (token RefreshToken) CreatedAt() time.Time  { return token.createdAt }

func (token RefreshToken) IsExpired(now time.Time) bool { return !now.Before(token.expiresAt) }
func (token RefreshToken) IsRevoked() bool              { return token.revokedAt != nil }
func (token RefreshToken) IsUsable(now time.Time) bool {
	return !token.IsRevoked() && !token.IsExpired(now)
}

func (token *RefreshToken) Revoke(now time.Time) error {
	if token.IsRevoked() {
		return ErrRefreshTokenRevoked
	}
	token.revokedAt = &now
	return nil
}
