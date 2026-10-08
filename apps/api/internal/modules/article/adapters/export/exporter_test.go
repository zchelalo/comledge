package exportadapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type fileStoreStub struct {
	ports.FileStore
	files       []domain.ArticleFile
	batchCalls  int
	singleCalls int
}

func (stub *fileStoreStub) ByIDsForArticle(
	context.Context,
	domain.ArticleID,
	[]domain.ArticleFileID,
) ([]domain.ArticleFile, error) {
	stub.batchCalls++
	return stub.files, nil
}

func (stub *fileStoreStub) ByID(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	stub.singleCalls++
	return domain.ArticleFile{}, ports.ErrArticleFileNotFound
}

type storageStub struct {
	sharedstorage.Storage
	getCalls int
	data     []byte
}

func (stub *storageStub) Get(context.Context, string, int64) (sharedstorage.Object, error) {
	stub.getCalls++
	return sharedstorage.Object{Data: stub.data}, nil
}

func TestExporterRendersAllFormats(t *testing.T) {
	article, version := exportFixture(t)
	exporter := New()
	options := ports.ExportOptions{Language: "en", Location: time.UTC}

	plain, err := exporter.Export(context.Background(), article, version, domain.ExportFormatPlainText, options)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain.Data) != "Texto plano áéíóú ñ" || plain.Filename != "export-test.txt" ||
		plain.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("plain export = %#v", plain)
	}

	pdf, err := exporter.Export(context.Background(), article, version, domain.ExportFormatPDF, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf.Data, []byte("%PDF")) || pdf.Filename != "export-test.pdf" ||
		pdf.ContentType != "application/pdf" {
		t.Fatalf("invalid PDF export")
	}
}

func TestImageForPDFConvertsGIFAndWebPToPNG(t *testing.T) {
	value := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White})
	value.SetColorIndex(0, 0, 1)
	var gifBytes bytes.Buffer
	if err := gif.Encode(&gifBytes, value, nil); err != nil {
		t.Fatal(err)
	}
	webpBytes, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
	if err != nil {
		t.Fatal(err)
	}

	for name, input := range map[string]struct {
		mime string
		data []byte
	}{
		"gif":  {mime: "image/gif", data: gifBytes.Bytes()},
		"webp": {mime: "image/webp", data: webpBytes},
	} {
		t.Run(name, func(t *testing.T) {
			converted, imageType := imageForPDF(input.mime, input.data)
			if imageType != "png" {
				t.Fatalf("imageType=%q", imageType)
			}
			if _, err := png.Decode(bytes.NewReader(converted)); err != nil {
				t.Fatalf("converted image is not PNG: %v", err)
			}
		})
	}
}

func TestLoadImagesBatchesAndCachesRepeatedReferences(t *testing.T) {
	paletted := image.NewPaletted(image.Rect(0, 0, 1, 1), color.Palette{color.Black, color.White})
	paletted.SetColorIndex(0, 0, 1)
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, paletted); err != nil {
		t.Fatal(err)
	}
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	uploader, _ := domain.NewUserID(uuid.NewV7())
	now := time.Now()
	file := domain.RehydrateArticleFile(
		fileID,
		articleID,
		"image.png",
		"articles/2026/01/01/image.png",
		"image/png",
		int64(pngData.Len()),
		enums.ArticleFileStatusAvailable,
		"s3",
		uploader,
		&now,
		now,
		now,
		nil,
		false,
	)
	files := &fileStoreStub{files: []domain.ArticleFile{file}}
	storage := &storageStub{data: pngData.Bytes()}
	exporter := &Exporter{files: files, storage: storage}
	blocks := []sharedpdf.Block{
		{Kind: sharedpdf.BlockImage, FileID: fileID.String()},
		{Kind: sharedpdf.BlockImage, FileID: fileID.String()},
	}

	exporter.loadImages(context.Background(), articleID, blocks)

	if files.batchCalls != 1 || files.singleCalls != 0 {
		t.Fatalf("batch=%d single=%d, want 1 and 0", files.batchCalls, files.singleCalls)
	}
	if storage.getCalls != 1 {
		t.Fatalf("storage Get calls = %d, want 1", storage.getCalls)
	}
	for index, block := range blocks {
		if block.ImageType != "png" || len(block.ImageData) == 0 {
			t.Fatalf("block %d was not loaded: %#v", index, block)
		}
	}
}

func exportFixture(t *testing.T) (domain.Article, domain.Version) {
	return exportFixtureWithContent(
		t,
		json.RawMessage(
			`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"contenido","marks":[{"type":"bold"}]}]}]}`,
		),
		"Texto plano áéíóú ñ",
	)
}

func exportFixtureWithContent(
	t *testing.T,
	content json.RawMessage,
	contentText string,
) (domain.Article, domain.Version) {
	t.Helper()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	slug, _ := domain.NewSlug("export-test")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, userID, userID, time.Now())
	versionID, _ := domain.NewVersionID(uuid.NewV7())
	title, _ := domain.NewTitle("Exportación")
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		content,
		contentText,
		enums.ArticleVersionStatusDraft,
		userID,
		userID,
		time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return article, version
}
