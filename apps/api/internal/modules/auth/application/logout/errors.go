package logout

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var ErrMissingRefreshToken = apperror.New(
	apperror.InvalidArgument,
	"missing_refresh_token",
	"refresh token is required",
)
