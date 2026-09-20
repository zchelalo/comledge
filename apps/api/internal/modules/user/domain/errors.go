package domain

import "errors"

var (
	ErrInvalidUserID           = errors.New("invalid user id")
	ErrInvalidRoleID           = errors.New("invalid role id")
	ErrInvalidPermissionID     = errors.New("invalid permission id")
	ErrInvalidUserEmail        = errors.New("invalid user email")
	ErrInvalidPersonName       = errors.New("invalid person name")
	ErrInvalidName             = errors.New("invalid name")
	ErrInvalidKey              = errors.New("invalid key")
	ErrInvalidPermissionEffect = errors.New("invalid permission effect")
	ErrUserDeleted             = errors.New("user is deleted")
)
