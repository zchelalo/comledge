package domain

import "errors"

var (
	ErrInvalidAccountID      = errors.New("invalid account id")
	ErrInvalidRefreshTokenID = errors.New("invalid refresh token id")
	ErrInvalidEmail          = errors.New("invalid email")
	ErrInvalidPasswordHash   = errors.New("invalid password hash")
	ErrInvalidTokenHash      = errors.New("invalid token hash")
	ErrAccountDeleted        = errors.New("account is deleted")
	ErrRefreshTokenRevoked   = errors.New("refresh token is revoked")
	ErrRefreshTokenExpired   = errors.New("refresh token is expired")
)
