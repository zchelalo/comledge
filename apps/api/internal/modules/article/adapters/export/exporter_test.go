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
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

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

	markdown, err := exporter.Export(context.Background(), article, version, domain.ExportFormatMarkdown, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(markdown.Data, []byte("# Exportación")) ||
		!bytes.Contains(markdown.Data, []byte("**contenido**")) ||
		markdown.Filename != "export-test.md" {
		t.Fatalf("markdown = %s", markdown.Data)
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

func TestExporterLocalizesMetadataAndFallsBackToContentText(t *testing.T) {
	article, version := exportFixtureWithContent(
		t,
		json.RawMessage(`{"type":"doc","content":[]}`),
		"Updated content",
	)
	exporter := New()
	location, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		t.Fatal(err)
	}

	markdown, err := exporter.Export(
		context.Background(),
		article,
		version,
		domain.ExportFormatMarkdown,
		ports.ExportOptions{
			Language:     "es",
			Location:     location,
			Contributors: []string{"alice@example.com", "bob@example.com"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"**Versión:**",
		"**Actualizado:** " + version.UpdatedAt().In(location).Format("02/01/2006 15:04 MST"),
		"**Contribuidores:** alice@example.com, bob@example.com",
		"Updated content",
	} {
		if !bytes.Contains(markdown.Data, []byte(expected)) {
			t.Fatalf("markdown missing %q:\n%s", expected, markdown.Data)
		}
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
