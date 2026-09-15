package pagination

import (
	"testing"

	"uuid"
)

func TestDirectedCursorRoundTrip(t *testing.T) {
	id := uuid.NewV7()
	for _, direction := range []string{DirectionNext, DirectionPrevious} {
		encoded := EncodeDirected(direction, id)
		actualDirection, actualID, err := DecodeDirected(encoded)
		if err != nil {
			t.Fatal(err)
		}
		if actualDirection != direction || actualID != id {
			t.Fatalf("decoded (%q, %s), want (%q, %s)", actualDirection, actualID, direction, id)
		}
	}
}

func TestDirectedCursorRejectsInvalidValue(t *testing.T) {
	if _, _, err := DecodeDirected("invalid"); err == nil {
		t.Fatal("expected invalid cursor error")
	}
}
