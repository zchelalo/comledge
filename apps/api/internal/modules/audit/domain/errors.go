package domain

import "errors"

var (
	ErrInvalidAuditEventID = errors.New("invalid audit event id")
	ErrInvalidEntityType   = errors.New("invalid audit entity type")
	ErrInvalidAction       = errors.New("invalid audit action")
)
