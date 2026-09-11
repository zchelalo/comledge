package login

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var ErrInvalidCredentials = apperror.New(apperror.InvalidArgument, "invalid_credentials", "invalid credentials")
