package s3storage

import (
	"errors"
	"strings"
	"testing"

	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
)

func TestReadAtMostRejectsOversizedObject(t *testing.T) {
	_, err := readAtMost(strings.NewReader("123456"), 5)
	if !errors.Is(err, sharedstorage.ErrObjectTooLarge) {
		t.Fatalf("error=%v", err)
	}
}

func TestReadAtMostAcceptsObjectAtLimit(t *testing.T) {
	data, err := readAtMost(strings.NewReader("12345"), 5)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "12345" {
		t.Fatalf("data=%q", data)
	}
}
