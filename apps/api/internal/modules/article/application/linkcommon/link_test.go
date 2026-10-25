package linkcommon

import (
	"errors"
	"testing"
)

func TestNormalizeAcceptsHTTPSLink(t *testing.T) {
	label, value, err := Normalize("  Drive folder ", " https://drive.google.com/drive/folders/abc ")
	if err != nil {
		t.Fatal(err)
	}
	if label != "Drive folder" || value != "https://drive.google.com/drive/folders/abc" {
		t.Fatalf("Normalize() = (%q, %q)", label, value)
	}
}

func TestNormalizeRejectsUnsafeLinks(t *testing.T) {
	for _, value := range []string{
		"http://example.com",
		"javascript:alert(1)",
		"https://user:secret@example.com",
		"https://",
		"",
	} {
		if _, _, err := Normalize("Resource", value); !errors.Is(err, ErrInvalidLinkURL) {
			t.Fatalf("Normalize(%q) error = %v, want ErrInvalidLinkURL", value, err)
		}
	}
}

func TestNormalizeRejectsEmptyLabel(t *testing.T) {
	if _, _, err := Normalize("  ", "https://example.com"); !errors.Is(err, ErrInvalidLinkLabel) {
		t.Fatalf("error = %v, want ErrInvalidLinkLabel", err)
	}
}
