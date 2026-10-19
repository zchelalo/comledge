package changepassword

import "github.com/zchelalo/comledge/apps/api/pkg/apperror"

var (
	ErrInvalidCurrentPassword = apperror.New(
		apperror.InvalidArgument,
		"invalid_current_password",
		"current password is incorrect",
	)
	ErrInvalidNewPassword = apperror.New(
		apperror.InvalidArgument,
		"invalid_new_password",
		"new password must be at least 12 characters and at most 72 bytes",
	)
	ErrPasswordUnchanged = apperror.New(
		apperror.InvalidArgument,
		"password_unchanged",
		"new password must be different from the current password",
	)
)
