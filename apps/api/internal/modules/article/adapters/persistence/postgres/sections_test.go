package postgres

import (
	"errors"
	"testing"
	"uuid"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func TestDecodeSectionCursorMapsInvalidBase64(t *testing.T) {
	_, err := decSection("not-a-cursor")
	if !errors.Is(err, apperror.ErrInvalidCursor) {
		t.Fatalf("error = %v, want invalid cursor", err)
	}
}

func TestShortSectionPageDoesNotReturnCursors(t *testing.T) {
	next, prev := sectionCursors([]articledb.Section{{ID: uuid.NewV7()}}, "", false)
	if next != "" || prev != "" {
		t.Fatalf("cursors = (%q, %q)", next, prev)
	}
}
