package domain

import "strings"

type PasswordHash struct{ value string }

func NewPasswordHash(value string) (PasswordHash, error) {
	if strings.TrimSpace(value) == "" {
		return PasswordHash{}, ErrInvalidPasswordHash
	}
	return PasswordHash{value: value}, nil
}

func (hash PasswordHash) String() string { return hash.value }
