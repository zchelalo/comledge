package ports

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrAccountNotFound      = apperror.New(apperror.NotFound, "account_not_found", "account not found")
	ErrRefreshTokenNotFound = apperror.New(apperror.NotFound, "refresh_token_not_found", "refresh token not found")
)
