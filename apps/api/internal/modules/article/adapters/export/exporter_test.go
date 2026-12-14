package exportadapter

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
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
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type fileStoreStub struct {
	ports.FileStore
	files       []domain.ArticleFile
	batchCalls  int
	singleCalls int
	err         error
}

func (stub *fileStoreStub) AvailableByIDsForArticle(
	context.Context,
	domain.ArticleID,
	[]domain.ArticleFileID,
) ([]domain.ArticleFile, error) {
	stub.batchCalls++
	if stub.err != nil {
		return nil, stub.err
	}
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
	err      error
}

func (stub *storageStub) Get(context.Context, string, int64) (sharedstorage.Object, error) {
	stub.getCalls++
	if stub.err != nil {
		return sharedstorage.Object{}, stub.err
	}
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
		nil,
		nil,
	)
	files := &fileStoreStub{files: []domain.ArticleFile{file}}
	storage := &storageStub{data: pngData.Bytes()}
	exporter := &Exporter{files: files, storage: storage}
	blocks := []sharedpdf.Block{
		{Kind: sharedpdf.BlockImage, FileID: fileID.String()},
		{Kind: sharedpdf.BlockImage, FileID: fileID.String()},
	}

	if err := exporter.loadImages(context.Background(), articleID, blocks); err != nil {
		t.Fatal(err)
	}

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

func TestExporterPDFToleratesNonBMPText(t *testing.T) {
	// Regression: a rune above 0xFFFF in the article text used to panic inside
	// fpdf while writing the document, surfacing as an internal server error.
	article, version := exportFixtureWithContent(
		t,
		json.RawMessage(
			`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Diagrama 😀 y más"}]},{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Sección 🚀"}]}]}`,
		),
		"Diagrama y más",
	)
	exporter := New()
	options := ports.ExportOptions{Language: "es", Location: time.UTC}

	pdf, err := exporter.Export(context.Background(), article, version, domain.ExportFormatPDF, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf.Data, []byte("%PDF")) || pdf.Filename != "export-test.pdf" {
		t.Fatalf("invalid PDF export")
	}
}

func TestExporterPDFEmbedsImageWithNonBMPText(t *testing.T) {
	var imageBytes bytes.Buffer
	value := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := range 40 {
			value.Set(x, y, color.RGBA{R: 15, G: 118, B: 110, A: 255})
		}
	}
	if err := png.Encode(&imageBytes, value); err != nil {
		t.Fatal(err)
	}

	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	content := fmt.Sprintf(
		`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Diagrama 😀"}]},{"type":"image","attrs":{"file_id":%q,"alt":"Diagrama"}}]}`,
		fileID.String(),
	)
	article, version := exportFixtureWithContent(t, json.RawMessage(content), "Diagrama")

	uploader, _ := domain.NewUserID(uuid.NewV7())
	now := time.Now()
	file := domain.RehydrateArticleFile(
		fileID,
		article.ID(),
		"diagram.png",
		"articles/2026/01/01/diagram.png",
		"image/png",
		int64(imageBytes.Len()),
		enums.ArticleFileStatusAvailable,
		"s3",
		uploader,
		&now,
		now,
		now,
		nil,
		false,
		nil,
		nil,
	)

	exporter := NewWithFiles(
		&fileStoreStub{files: []domain.ArticleFile{file}},
		&storageStub{data: imageBytes.Bytes()},
		1<<20,
	)
	pdf, err := exporter.Export(
		context.Background(),
		article,
		version,
		domain.ExportFormatPDF,
		ports.ExportOptions{Language: "es", Location: time.UTC},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf.Data, []byte("%PDF")) || !bytes.Contains(pdf.Data, []byte("/Subtype /Image")) {
		t.Fatalf("expected a PDF embedding the image, got %d bytes", len(pdf.Data))
	}
}

func TestExporterPDFRendersFileTree(t *testing.T) {
	// Folder and document icons are outside the BMP, so they must follow the
	// native vector path instead of the replacement-character fallback.
	article, version := exportFixtureWithContent(
		t,
		json.RawMessage(
			`{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"La estructura es:"},{"type":"hardBreak"},{"type":"text","text":"📁 [Base de Datos]","marks":[{"type":"link","attrs":{"href":"https://example.com/folder"}}]},{"type":"hardBreak"},{"type":"text","text":"└── 📁 [Módulo] (e.g., ACCOUNTING)"},{"type":"hardBreak"},{"type":"text","text":"    └── 📄 sp_generar_asiento.sql","marks":[{"type":"code"}]}]}]}`,
		),
		"Esquema de carpetas",
	)
	exporter := New()
	options := ports.ExportOptions{Language: "es", Location: time.UTC}

	pdf, err := exporter.Export(context.Background(), article, version, domain.ExportFormatPDF, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf.Data, []byte("%PDF")) || pdf.Filename != "export-test.pdf" {
		t.Fatalf("invalid PDF export")
	}
	if !bytes.Contains(pdf.Data, []byte("https://example.com/folder")) {
		t.Fatal("expected the tree link annotation")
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

func exportImageFixture(t *testing.T) (domain.ArticleID, domain.ArticleFile, []sharedpdf.Block, []byte) {
	t.Helper()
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
		nil,
		nil,
	)
	blocks := []sharedpdf.Block{{Kind: sharedpdf.BlockImage, FileID: fileID.String()}}
	return articleID, file, blocks, pngData.Bytes()
}

func TestLoadImagesPropagatesStoreFailure(t *testing.T) {
	articleID, _, blocks, pngData := exportImageFixture(t)
	failure := errors.New("persistence down")
	exporter := &Exporter{
		files:   &fileStoreStub{err: failure},
		storage: &storageStub{data: pngData},
	}

	err := exporter.loadImages(context.Background(), articleID, blocks)
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v, want the store failure", err)
	}
}

func TestLoadImagesRejectsUnexpectedStorageFailure(t *testing.T) {
	articleID, file, blocks, pngData := exportImageFixture(t)
	exporter := &Exporter{
		files:   &fileStoreStub{files: []domain.ArticleFile{file}},
		storage: &storageStub{data: pngData, err: errors.New("access denied")},
	}

	err := exporter.loadImages(context.Background(), articleID, blocks)
	if !errors.Is(err, ErrExportUnavailable) {
		t.Fatalf("err = %v, want ErrExportUnavailable", err)
	}
	if errors.Is(err, sharedstorage.ErrObjectNotFound) {
		t.Fatal("a storage failure must not be reported as a missing object")
	}
}

func TestLoadImagesDegradesMissingObjectToPlaceholder(t *testing.T) {
	articleID, file, blocks, _ := exportImageFixture(t)
	exporter := &Exporter{
		files:   &fileStoreStub{files: []domain.ArticleFile{file}},
		storage: &storageStub{err: sharedstorage.ErrObjectNotFound},
	}

	if err := exporter.loadImages(context.Background(), articleID, blocks); err != nil {
		t.Fatalf("a missing object must degrade to a placeholder: %v", err)
	}
	if len(blocks[0].ImageData) != 0 {
		t.Fatal("the missing object must not be attached to the block")
	}
}

func TestLoadImagesPreservesContextCancellation(t *testing.T) {
	articleID, file, blocks, pngData := exportImageFixture(t)
	exporter := &Exporter{
		files:   &fileStoreStub{files: []domain.ArticleFile{file}},
		storage: &storageStub{data: pngData, err: context.Canceled},
	}

	err := exporter.loadImages(context.Background(), articleID, blocks)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want the cancellation", err)
	}
	if _, wrapped := apperror.As(err); wrapped {
		t.Fatalf("a cancellation must not be reported as an application error: %#v", err)
	}
}
