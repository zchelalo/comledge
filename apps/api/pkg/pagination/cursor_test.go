package pagination

import (
	"errors"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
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

func TestCursorRejectsInvalidValueAsTypedError(t *testing.T) {
	if _, err := DecodeCursor("not-a-cursor"); !errors.Is(err, apperror.ErrInvalidCursor) {
		t.Fatalf("error = %v, want ErrInvalidCursor", err)
	}
}
