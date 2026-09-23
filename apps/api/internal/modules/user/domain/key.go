package domain

import (
	"regexp"
	"strings"
)

var roleKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type Key struct{ value string }

func NewKey(value string) (Key, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Key{}, ErrInvalidKey
	}
	return Key{value: value}, nil
}

func NewRoleKey(value string) (Key, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 50 || strings.EqualFold(value, "new") || !roleKeyPattern.MatchString(value) {
		return Key{}, ErrInvalidKey
	}
	return Key{value: value}, nil
}

func (key Key) String() string { return key.value }
