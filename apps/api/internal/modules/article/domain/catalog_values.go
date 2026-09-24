package domain

import (
	"regexp"
	"strings"
)

var catalogKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

func ValidateCatalogKey(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 50 || strings.EqualFold(value, "new") || !catalogKeyPattern.MatchString(value) {
		return "", ErrInvalidCatalogKey
	}
	return value, nil
}

func ValidateCatalogName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 100 {
		return "", ErrInvalidCatalogName
	}
	return value, nil
}
