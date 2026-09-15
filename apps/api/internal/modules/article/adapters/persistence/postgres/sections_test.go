package postgres

import (
	"errors"
	"testing"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func TestDecodeSectionCursorMapsInvalidBase64(t *testing.T) {
	_, err := decSection("not-a-cursor")
	if !errors.Is(err, apperror.ErrInvalidCursor) {
		t.Fatalf("error = %v, want invalid cursor", err)
	}
}
