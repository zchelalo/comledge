package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxPersonNamePartLength = 100

type PersonName struct {
	firstName      string
	secondName     string
	firstLastName  string
	secondLastName string
}

func NewPersonName(
	firstName string,
	secondName string,
	firstLastName string,
	secondLastName string,
) (PersonName, error) {
	parts := []*string{&firstName, &secondName, &firstLastName, &secondLastName}
	for _, part := range parts {
		*part = strings.TrimSpace(*part)
		if utf8.RuneCountInString(*part) > maxPersonNamePartLength || containsControl(*part) {
			return PersonName{}, ErrInvalidPersonName
		}
	}
	return PersonName{
		firstName:      firstName,
		secondName:     secondName,
		firstLastName:  firstLastName,
		secondLastName: secondLastName,
	}, nil
}

func (name PersonName) FirstName() string { return name.firstName }

func (name PersonName) SecondName() string { return name.secondName }

func (name PersonName) FirstLastName() string { return name.firstLastName }

func (name PersonName) SecondLastName() string { return name.secondLastName }

func (name PersonName) HasName() bool {
	return name.firstName != "" && name.firstLastName != ""
}

func (name PersonName) DisplayName() string {
	parts := []string{name.firstName, name.secondName, name.firstLastName, name.secondLastName}
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, part)
		}
	}
	return strings.Join(result, " ")
}

func (name PersonName) Equal(other PersonName) bool {
	return name == other
}

func containsControl(value string) bool {
	for _, character := range value {
		if unicode.IsControl(character) {
			return true
		}
	}
	return false
}
