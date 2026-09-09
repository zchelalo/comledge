package domain

import "uuid"

type UserID struct{ value uuid.UUID }

func NewUserID(value uuid.UUID) (UserID, error) {
	if value == uuid.Nil() {
		return UserID{}, ErrInvalidUserID
	}
	return UserID{value: value}, nil
}

func (id UserID) UUID() uuid.UUID { return id.value }
func (id UserID) String() string  { return id.value.String() }

type RoleID struct{ value uuid.UUID }

func NewRoleID(value uuid.UUID) (RoleID, error) {
	if value == uuid.Nil() {
		return RoleID{}, ErrInvalidRoleID
	}
	return RoleID{value: value}, nil
}

func (id RoleID) UUID() uuid.UUID { return id.value }
func (id RoleID) String() string  { return id.value.String() }

type PermissionID struct{ value uuid.UUID }

func NewPermissionID(value uuid.UUID) (PermissionID, error) {
	if value == uuid.Nil() {
		return PermissionID{}, ErrInvalidPermissionID
	}
	return PermissionID{value: value}, nil
}

func (id PermissionID) UUID() uuid.UUID { return id.value }
func (id PermissionID) String() string  { return id.value.String() }
