package s3storage

import (
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
)

func TestDownloadInputForcesAttachmentDownload(t *testing.T) {
	input := downloadInput("bucket", "articles/2026/11/19/file-setup.ps1", "setup.ps1")
	if got := aws.ToString(input.ResponseContentDisposition); !strings.HasPrefix(got, "attachment;") {
		t.Fatalf("disposition = %q, want attachment", got)
	}
	if got := aws.ToString(input.ResponseContentType); got != binaryContentType {
		t.Fatalf("content type = %q, want %q", got, binaryContentType)
	}
}

func TestDownloadInputKeepsInlineImagesInline(t *testing.T) {
	input := downloadInput("bucket", "articles/2026/11/19/file-image.png", "")
	if input.ResponseContentDisposition != nil || input.ResponseContentType != nil {
		t.Fatal("inline images must keep the stored content type and disposition")
	}
}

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
