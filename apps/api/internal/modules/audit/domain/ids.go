package domain

import "uuid"

type (
	EventID struct{ value uuid.UUID }
	UserID  struct{ value uuid.UUID }
)

func NewEventID(value uuid.UUID) (EventID, error) {
	if value == uuid.Nil() {
		return EventID{}, ErrInvalidAuditEventID
	}
	return EventID{value: value}, nil
}

func NewUserID(value uuid.UUID) (UserID, error) {
	if value == uuid.Nil() {
		return UserID{}, nil
	}
	return UserID{value: value}, nil
}

func (id EventID) UUID() uuid.UUID { return id.value }
func (id EventID) String() string  { return id.value.String() }
func (id UserID) UUID() uuid.UUID  { return id.value }
func (id UserID) String() string   { return id.value.String() }
