package requestupload

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
)

func newValidationUseCase() *UseCase {
	return New(
		Config{
			AttachmentMaxBytes:  200,
			InlineImageMaxBytes: 100,
			Provider:            "s3",
			UploadURLTTL:        time.Minute,
		},
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
}

func TestExecuteRejectsDocumentAsInlineImage(t *testing.T) {
	useCase := newValidationUseCase()
	_, err := useCase.Execute(
		context.Background(),
		Command{
			OriginalName: "document.pdf",
			MimeType:     "application/pdf",
			SizeBytes:    10,
			InlineImage:  true,
		},
	)
	if !errors.Is(err, ErrInlineImageNotImage) {
		t.Fatalf("error = %v, want ErrInlineImageNotImage", err)
	}
}

func TestExecuteRejectsMalformedMimeType(t *testing.T) {
	useCase := newValidationUseCase()
	_, err := useCase.Execute(
		context.Background(),
		Command{
			OriginalName: "page.html",
			MimeType:     "not a media type",
			SizeBytes:    10,
		},
	)
	if !errors.Is(err, filecommon.ErrInvalidMimeType) {
		t.Fatalf("error = %v, want ErrInvalidMimeType", err)
	}
}

func TestExecuteRejectsInvalidInlineImageSize(t *testing.T) {
	useCase := newValidationUseCase()
	_, err := useCase.Execute(
		context.Background(),
		Command{
			OriginalName: "image.png",
			MimeType:     "image/png",
			SizeBytes:    0,
			InlineImage:  true,
		},
	)
	if !errors.Is(err, filecommon.ErrInvalidFileSize) {
		t.Fatalf("error = %v, want ErrInvalidFileSize", err)
	}
}
