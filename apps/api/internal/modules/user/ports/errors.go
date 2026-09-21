package ports

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrUserNotFound                  = apperror.New(apperror.NotFound, "user_not_found", "user not found")
	ErrRoleNotFound                  = apperror.New(apperror.NotFound, "role_not_found", "role not found")
	ErrPermissionNotFound            = apperror.New(apperror.NotFound, "permission_not_found", "permission not found")
	ErrEmailTaken                    = apperror.New(apperror.Conflict, "email_taken", "email is already in use")
	ErrEmailBelongsToDeactivatedUser = apperror.New(
		apperror.Conflict,
		"email_belongs_to_deactivated_user",
		"email belongs to a deactivated user",
	)
	ErrCannotDeactivateSelf = apperror.New(
		apperror.InvalidArgument,
		"cannot_deactivate_self",
		"users cannot deactivate themselves",
	)
	ErrCannotRotateOwnPassword = apperror.New(
		apperror.InvalidArgument,
		"cannot_rotate_own_password",
		"users cannot rotate their own password from administration",
	)
	ErrLastSuperadmin = apperror.New(
		apperror.Conflict,
		"last_superadmin",
		"the last active superadmin cannot be removed",
	)
	ErrSystemAdminDirectOnly = apperror.New(
		apperror.InvalidArgument,
		"system_admin_direct_only",
		"system.admin can only be assigned directly to a user",
	)
	ErrSystemAdminRequiresSuperadmin = apperror.New(
		apperror.Forbidden,
		"system_admin_requires_superadmin",
		"only a superadmin can manage system.admin",
	)
	ErrSystemAdminAllowOnly = apperror.New(
		apperror.InvalidArgument,
		"system_admin_allow_only",
		"system.admin can only be assigned with allow; remove it to revoke access",
	)
)
