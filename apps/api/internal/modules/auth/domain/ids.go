package domain

import "uuid"

type AccountID struct{ value uuid.UUID }

func NewAccountID(value uuid.UUID) (AccountID, error) {
	if value == uuid.Nil() {
		return AccountID{}, ErrInvalidAccountID
	}
	return AccountID{value: value}, nil
}

func (id AccountID) UUID() uuid.UUID { return id.value }
func (id AccountID) String() string  { return id.value.String() }

type RefreshTokenID struct{ value uuid.UUID }

func NewRefreshTokenID(value uuid.UUID) (RefreshTokenID, error) {
	if value == uuid.Nil() {
		return RefreshTokenID{}, ErrInvalidRefreshTokenID
	}
	return RefreshTokenID{value: value}, nil
}

func (id RefreshTokenID) UUID() uuid.UUID { return id.value }
func (id RefreshTokenID) String() string  { return id.value.String() }
