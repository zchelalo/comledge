package domain

import (
	"strings"
	"testing"
)

func TestPersonNameBuildsDisplayName(t *testing.T) {
	name, err := NewPersonName(
		" María ",
		"José",
		" García ",
		"López",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !name.HasName() || name.DisplayName() != "María José García López" {
		t.Fatalf("name=%#v display=%q", name, name.DisplayName())
	}
}

func TestPersonNameBuildsDisplayNameWithoutOptionalParts(t *testing.T) {
	name, err := NewPersonName(
		"María",
		"",
		"García",
		"López",
	)
	if err != nil {
		t.Fatal(err)
	}
	if name.DisplayName() != "María García López" {
		t.Fatalf("display=%q", name.DisplayName())
	}
}

func TestPersonNameRejectsInvalidParts(t *testing.T) {
	for _, value := range []string{"bad\nname", strings.Repeat("a", 101)} {
		if _, err := NewPersonName(
			value,
			"",
			"Last",
			"",
		); err != ErrInvalidPersonName {
			t.Fatalf("value=%q error=%v", value, err)
		}
	}
}
