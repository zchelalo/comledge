package domain

import (
	"net/mail"
	"strings"
)

type Email struct{ value string }

func NewEmail(value string) (Email, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return Email{}, ErrInvalidUserEmail
	}
	return Email{value: value}, nil
}

func (email Email) String() string { return email.value }
