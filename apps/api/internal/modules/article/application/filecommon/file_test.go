package filecommon

import (
	"strings"
	"testing"
	"time"
	"uuid"
)

func TestValidateUploadAndBuildStoragePath(t *testing.T) {
	if err := ValidateUpload("image.png", "image/png", 10, 100); err != nil {
		t.Fatal(err)
	}
	if err := ValidateUpload("image.exe", "application/octet-stream", 10, 100); err != ErrInvalidMimeType {
		t.Fatalf("error=%v", err)
	}
	if err := ValidateUpload("large.png", "image/png", 101, 100); err != ErrInvalidFileSize {
		t.Fatalf("error=%v", err)
	}
	path := BuildStoragePath(uuid.NewV7(), "../Mi Imagen Ñ.png", time.Date(2026, 9, 17, 0, 0, 0, 0, time.UTC))
	if !strings.HasPrefix(path, "articles/2026/09/17/") || strings.Contains(path, "..") ||
		!strings.Contains(path, "mi-imagen") {
		t.Fatalf("path=%q", path)
	}
}
