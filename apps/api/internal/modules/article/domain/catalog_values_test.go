package domain

import "testing"

func TestValidateCatalogKey(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"", "new", "not safe", "key/part"} {
		if _, err := ValidateCatalogKey(value); err == nil {
			t.Fatalf("ValidateCatalogKey(%q) succeeded, want error", value)
		}
	}

	value, err := ValidateCatalogKey(" guide.v2 ")
	if err != nil {
		t.Fatalf("ValidateCatalogKey returned error: %v", err)
	}
	if value != "guide.v2" {
		t.Fatalf("ValidateCatalogKey returned %q", value)
	}
}

func TestValidateCatalogName(t *testing.T) {
	t.Parallel()

	value, err := ValidateCatalogName(" Guide ")
	if err != nil {
		t.Fatalf("ValidateCatalogName returned error: %v", err)
	}
	if value != "Guide" {
		t.Fatalf("ValidateCatalogName returned %q", value)
	}
}
