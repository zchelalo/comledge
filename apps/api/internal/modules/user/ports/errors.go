package ports

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrUserNotFound       = apperror.New(apperror.NotFound, "user_not_found", "user not found")
	ErrRoleNotFound       = apperror.New(apperror.NotFound, "role_not_found", "role not found")
	ErrPermissionNotFound = apperror.New(apperror.NotFound, "permission_not_found", "permission not found")
)
