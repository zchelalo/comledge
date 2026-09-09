package domain

import "strings"

type TokenHash struct{ value string }

func NewTokenHash(value string) (TokenHash, error) {
	if strings.TrimSpace(value) == "" {
		return TokenHash{}, ErrInvalidTokenHash
	}
	return TokenHash{value: value}, nil
}

func (hash TokenHash) String() string { return hash.value }
