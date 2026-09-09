package domain

import "strings"

type Name struct{ value string }

func NewName(value string) (Name, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Name{}, ErrInvalidName
	}
	return Name{value: value}, nil
}

func (name Name) String() string { return name.value }
