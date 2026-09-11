package refresh

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var ErrInvalidRefreshToken = apperror.New(apperror.InvalidArgument, "invalid_refresh_token", "invalid refresh token")
