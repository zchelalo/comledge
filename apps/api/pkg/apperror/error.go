package apperror

import (
	"errors"
	"fmt"
)

type Kind string

const (
	InvalidArgument Kind = "invalid_argument"
	Forbidden       Kind = "forbidden"
	NotFound        Kind = "not_found"
	Conflict        Kind = "conflict"
	Unavailable     Kind = "unavailable"
	Internal        Kind = "internal"
)

type Error struct {
	Kind    Kind
	Code    string
	Message string
	Op      string
	Cause   error
}

func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

func Wrap(op string, kind Kind, code, message string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: message, Op: op, Cause: cause}
}

var (
	ErrInvalidLimit           = New(InvalidArgument, "invalid_limit", "limit must be greater than 0")
	ErrInvalidCursor          = New(InvalidArgument, "invalid_cursor", "invalid cursor")
	ErrMapping                = New(Internal, "persistence_mapping_error", "stored data could not be mapped")
	ErrInvalidPermissionScope = New(
		InvalidArgument,
		"invalid_permission_scope",
		"the permission is not valid for this resource",
	)
	ErrInvalidPermissionEffect = New(
		InvalidArgument,
		"invalid_permission_effect",
		"permission effect must be allow or deny",
	)
)

func (e *Error) At(op string) *Error {
	return &Error{Kind: e.Kind, Code: e.Code, Message: e.Message, Op: op, Cause: e.Cause}
}

func (e *Error) Because(cause error) *Error {
	return &Error{Kind: e.Kind, Code: e.Code, Message: e.Message, Op: e.Op, Cause: cause}
}

func (e *Error) Error() string {
	if e.Op == "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s: %s", e.Op, e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Cause }

func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e.Kind == t.Kind && e.Code == t.Code
}

func As(err error) (*Error, bool) {
	var target *Error
	if !errors.As(err, &target) {
		return nil, false
	}
	return target, true
}

// IsExpected reports whether the error describes an expected client-facing
// condition: invalid input, a denied authorization, a missing resource, or a
// conflict. Unexpected and infrastructure failures return false.
func IsExpected(err error) bool {
	target, ok := As(err)
	if !ok {
		return false
	}
	switch target.Kind {
	case InvalidArgument, Forbidden, NotFound, Conflict:
		return true
	default:
		return false
	}
}
