package domain

import "strings"

type (
	Slug  struct{ value string }
	Title struct{ value string }
)

func NewSlug(value string) (Slug, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Slug{}, ErrInvalidSlug
	}
	return Slug{value: value}, nil
}

func NewTitle(value string) (Title, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return Title{}, ErrInvalidTitle
	}
	return Title{value: value}, nil
}

func (slug Slug) String() string   { return slug.value }
func (title Title) String() string { return title.value }
