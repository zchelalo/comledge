package domain

import "strings"

type Key struct{ value string }

func NewKey(value string) (Key, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Key{}, ErrInvalidKey
	}
	return Key{value: value}, nil
}

func (key Key) String() string { return key.value }
