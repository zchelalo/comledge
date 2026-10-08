package filecommon

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type referenceFileStore struct {
	ports.FileStore
	files []domain.ArticleFile
}

func (store referenceFileStore) ListByArticleAndIDs(
	context.Context,
	domain.ArticleID,
	[]domain.ArticleFileID,
) ([]domain.ArticleFile, error) {
	return store.files, nil
}

func TestContentFileIDsExtractsDistinctAttachments(t *testing.T) {
	raw := []byte(`{
		"type": "doc",
		"content": [
			{"type": "image", "attrs": {"file_id": "00000000-0000-7000-8000-000000000001"}},
			{"type": "paragraph", "content": [
				{"type": "image", "attrs": {"file_id": "00000000-0000-7000-8000-000000000001"}},
				{"type": "image", "attrs": {"file_id": "00000000-0000-7000-8000-000000000002"}}
			]}
		]
	}`)
	ids := ContentFileIDs(raw)
	if len(ids) != 2 {
		t.Fatalf("ids = %v, want 2 distinct references", ids)
	}
}

func TestContentFileIDsIgnoresMalformedReferences(t *testing.T) {
	ids := ContentFileIDs([]byte(`{"attrs":{"file_id":"temp-1"}}`))
	if len(ids) != 0 {
		t.Fatalf("ids = %v, want no references", ids)
	}
}

func TestValidateContentFileReferencesRejectsUnavailableFile(t *testing.T) {
	now := time.Now().UTC()
	id, _ := domain.NewArticleFileID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	userID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	file := domain.NewArticleFile(id, articleID, "image.png", "articles/image.png", "image/png", 10, "s3", userID, true, now)
	file.MarkError(now)
	content := []byte(`{"attrs":{"file_id":"00000000-0000-7000-8000-000000000001"}}`)

	err := ValidateContentFileReferences(
		context.Background(),
		referenceFileStore{files: []domain.ArticleFile{file}},
		articleID,
		content,
	)
	if !errors.Is(err, ports.ErrArticleFileNotReady) {
		t.Fatalf("err = %v, want ErrArticleFileNotReady", err)
	}
}

func TestValidateContentFileReferencesAcceptsAvailableFile(t *testing.T) {
	now := time.Now().UTC()
	id, _ := domain.NewArticleFileID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	userID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	file := domain.NewArticleFile(id, articleID, "image.png", "articles/image.png", "image/png", 10, "s3", userID, true, now)
	file.MarkAvailable(now)
	content := []byte(`{"attrs":{"file_id":"00000000-0000-7000-8000-000000000001"}}`)

	err := ValidateContentFileReferences(
		context.Background(),
		referenceFileStore{files: []domain.ArticleFile{file}},
		articleID,
		content,
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestValidateContentFileReferencesSkipsContentWithoutReferences(t *testing.T) {
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	err := ValidateContentFileReferences(
		context.Background(),
		referenceFileStore{},
		articleID,
		[]byte(`{"type":"doc"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestIsInlineImageMimeType(t *testing.T) {
	if !IsInlineImageMimeType("image/png") || IsInlineImageMimeType("application/pdf") {
		t.Fatal("unexpected inline image mime classification")
	}
}
