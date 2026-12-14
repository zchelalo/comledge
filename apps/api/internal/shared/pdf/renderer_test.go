package pdf

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"sync"
	"testing"
)

// A 1x1 grayscale, 8-bit, interlaced PNG: Go decodes it, but fpdf rejects
// interlace, which used to abort the whole document.
const interlacedPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAAAAAFNeavDAAAADklEQVR4nGJgAAQAAP//AAIAAUu7KZ8AAAAASUVORK5CYII="

func TestRenderMarkdownSupportsRichBlocks(t *testing.T) {
	checked := true
	document := Document{Title: "Artículo ñ", Blocks: []Block{
		{Kind: BlockHeading, Level: 2, Spans: []Span{{Text: "Introducción"}}},
		{
			Kind:  BlockParagraph,
			Spans: []Span{{Text: "Texto ", Bold: true}, {Text: "útil", Link: "https://example.com"}},
		},
		{Kind: BlockTaskList, Items: []ListItem{{Spans: []Span{{Text: "Terminado"}}, Checked: &checked}}},
		{Kind: BlockCode, Language: "go", Spans: []Span{{Text: "fmt.Println(\"hola\")"}}},
		{Kind: BlockTable, Rows: []TableRow{
			{Cells: []TableCell{{Header: true, Spans: []Span{{Text: "Columna"}}}}},
			{Cells: []TableCell{{Spans: []Span{{Text: "Valor"}}}}},
		}},
	}}

	result := string(RenderMarkdown(document))
	expectedValues := []string{
		"# Artículo ñ",
		"## Introducción",
		"**Texto ",
		"[útil](https://example.com)",
		"- [x] Terminado",
		"```go",
		"| Columna |",
	}
	for _, expected := range expectedValues {
		if !strings.Contains(result, expected) {
			t.Fatalf("markdown missing %q:\n%s", expected, result)
		}
	}
}

func TestNativeRendererCreatesPDFWithSpanishTextAndMultiplePages(t *testing.T) {
	paragraphs := make([]Block, 0, 160)
	for range 160 {
		paragraphs = append(
			paragraphs,
			Block{
				Kind:  BlockParagraph,
				Spans: []Span{{Text: "Información clínica: á é í ó ú ñ ü ¿pregunta? ¡respuesta!"}},
			},
		)
	}
	document := Document{
		Title:    "Documento de prueba",
		Metadata: []Field{{Label: "Versión", Value: "1"}},
		Blocks:   paragraphs,
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || len(result) < 5000 {
		t.Fatalf("invalid PDF: prefix=%q size=%d", result[:min(4, len(result))], len(result))
	}
	if bytes.Count(result, []byte("/Type /Page")) < 2 {
		t.Fatalf("expected multiple pages")
	}
}

func TestNativeRendererSupportsRichBlocks(t *testing.T) {
	checked := true
	document := Document{Title: "Rich text", Blocks: []Block{
		{Kind: BlockHeading, Level: 2, Spans: []Span{{Text: "Heading"}}},
		{
			Kind: BlockParagraph,
			Spans: []Span{
				{Text: "bold", Bold: true},
				{Text: " italic", Italic: true},
				{Text: " underline", Underline: true},
				{Text: " strike", Strike: true},
				{Text: " highlight", Highlight: "yellow"},
				{Text: " link", Link: "https://example.com"},
			},
		},
		{Kind: BlockBulletList, Items: []ListItem{{Spans: []Span{{Text: "Bullet"}}}}},
		{Kind: BlockOrderedList, Items: []ListItem{{Spans: []Span{{Text: "First"}}}}},
		{Kind: BlockTaskList, Items: []ListItem{{Spans: []Span{{Text: "Done"}}, Checked: &checked}}},
		{Kind: BlockBlockquote, Spans: []Span{{Text: "Quote"}}},
		{Kind: BlockCode, Spans: []Span{{Text: "const value = 1"}}},
		{Kind: BlockHorizontalRule},
		{
			Kind: BlockTable,
			Rows: []TableRow{
				{Cells: []TableCell{{Header: true, Spans: []Span{{Text: "Header"}}}}},
				{Cells: []TableCell{{Spans: []Span{{Text: "Cell"}}}}},
			},
		},
		{Kind: BlockImage, Alt: "Reference"},
	}}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) {
		t.Fatal("expected PDF output")
	}
}

func TestNativeRendererEmbedsPNGImage(t *testing.T) {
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
	document := Document{
		Title: "Image",
		Blocks: []Block{
			{Kind: BlockImage, FileID: "image-id", Alt: "Embedded", ImageData: imageBytes.Bytes(), ImageType: "png"},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || !bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected embedded image in PDF")
	}
}

func TestFitImageKeepsNaturalSizeAndScalesDown(t *testing.T) {
	const tolerance = 0.01
	width, height := fitImage(40, 20, 174, 100)
	if math.Abs(width-10.583) > tolerance || math.Abs(height-5.292) > tolerance {
		t.Fatalf("natural size = %.3fx%.3f, want ~10.58x5.29", width, height)
	}
	width, height = fitImage(4000, 2000, 174, 100)
	if math.Abs(width-174) > tolerance || math.Abs(height-87) > tolerance {
		t.Fatalf("wide image = %.3fx%.3f, want 174x87", width, height)
	}
	width, height = fitImage(1000, 4000, 174, 100)
	if math.Abs(width-25) > tolerance || math.Abs(height-100) > tolerance {
		t.Fatalf("tall image = %.3fx%.3f, want 25x100", width, height)
	}
}

func TestNativeRendererDrawsSmallImageAtNaturalSize(t *testing.T) {
	var imageBytes bytes.Buffer
	value := image.NewRGBA(image.Rect(0, 0, 40, 20))
	if err := png.Encode(&imageBytes, value); err != nil {
		t.Fatal(err)
	}
	state := newRenderState(DefaultStyles(), "en")
	state.pdf.SetCompression(false)
	state.pdf.AddPage()
	state.image(Block{
		Kind:      BlockImage,
		FileID:    "small",
		ImageData: imageBytes.Bytes(),
		ImageType: "png",
	})
	var output bytes.Buffer
	if err := state.pdf.Output(&output); err != nil {
		t.Fatal(err)
	}
	content := output.String()
	// A 40x20 px image at 96 px/inch is ~10.58x5.29 mm (30x15 pt), far from the
	// printable width, so the draw matrix must not stretch it to the page.
	if !strings.Contains(content, "30.00000 0 0 15.00000") {
		t.Fatalf("small image was not drawn at its natural size:\n%s", content)
	}
}

func TestNativeRendererUsesPlaceholderForInterlacedPNG(t *testing.T) {
	interlaced, err := base64.StdEncoding.DecodeString(interlacedPNG)
	if err != nil {
		t.Fatal(err)
	}
	var supported bytes.Buffer
	value := image.NewRGBA(image.Rect(0, 0, 4, 4))
	if err := png.Encode(&supported, value); err != nil {
		t.Fatal(err)
	}
	// The unsupported image comes first: only clearing the error raised by that
	// registration lets the supported image and the remaining blocks render.
	document := Document{
		Title: "Unsupported image",
		Blocks: []Block{
			{
				Kind:      BlockImage,
				FileID:    "interlaced",
				Alt:       "Interlaced",
				ImageData: interlaced,
				ImageType: "png",
			},
			{
				Kind:      BlockImage,
				FileID:    "supported",
				Alt:       "Supported",
				ImageData: supported.Bytes(),
				ImageType: "png",
			},
			{Kind: BlockParagraph, Spans: []Span{{Text: "After the images"}}},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatalf("an unsupported image must not abort the document: %v", err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || !bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected the supported image to still be embedded")
	}
}

func TestNativeRendererReusesRepeatedFileReference(t *testing.T) {
	var imageBytes bytes.Buffer
	value := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if err := png.Encode(&imageBytes, value); err != nil {
		t.Fatal(err)
	}
	block := Block{
		Kind:      BlockImage,
		FileID:    "same-file",
		Alt:       "Twice",
		ImageData: imageBytes.Bytes(),
		ImageType: "png",
	}
	document := Document{
		Title:  "Repeated image",
		Blocks: []Block{block, block},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || !bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected the repeated image to be drawn twice")
	}
}

func TestNativeRendererUsesPlaceholderForInvalidImageBytes(t *testing.T) {
	document := Document{
		Title: "Invalid image",
		Blocks: []Block{
			{Kind: BlockImage, FileID: "image-id", Alt: "Corrupt", ImageData: []byte("not a png"), ImageType: "png"},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected a PDF with an image placeholder")
	}
}

func TestNativeRendererUsesPlaceholderForPDFAttachment(t *testing.T) {
	document := Document{
		Title: "PDF attachment",
		Blocks: []Block{
			{
				Kind:      BlockImage,
				FileID:    "file-id",
				Alt:       "Document",
				ImageType: "pdf",
			},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected a PDF attachment placeholder")
	}
}

func TestNativeRendererUsesPlaceholderForTruncatedPNG(t *testing.T) {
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
	truncated := imageBytes.Bytes()[:len(imageBytes.Bytes())/2]
	if _, err := png.DecodeConfig(bytes.NewReader(truncated)); err != nil {
		t.Fatalf("fixture must have a valid PNG header: %v", err)
	}
	document := Document{
		Title: "Truncated image",
		Blocks: []Block{
			{Kind: BlockImage, FileID: "image-id", Alt: "Truncated", ImageData: truncated, ImageType: "png"},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) || bytes.Contains(result, []byte("/Subtype /Image")) {
		t.Fatal("expected a PDF with an image placeholder")
	}
}

func TestNativeRendererIsSafeForConcurrentUse(t *testing.T) {
	renderer := NewNativeRenderer(DefaultStyles())
	document := Document{
		Title:  "Concurrent",
		Blocks: []Block{{Kind: BlockParagraph, Spans: []Span{{Text: "Contenido"}}}},
	}
	var wait sync.WaitGroup
	errors := make(chan error, 10)
	for range 10 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			result, err := renderer.Render(context.Background(), document)
			if err == nil && !bytes.HasPrefix(result, []byte("%PDF")) {
				err = context.Canceled
			}
			errors <- err
		}()
	}
	wait.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestSanitizeTextReplacesNonBMPRunes(t *testing.T) {
	if got := sanitizeText("áéíóú ñ 😀 漢"); got != "áéíóú ñ \uFFFD 漢" {
		t.Fatalf("sanitizeText = %q", got)
	}
	if got := sanitizeText("sin cambios"); got != "sin cambios" {
		t.Fatalf("sanitizeText changed plain text: %q", got)
	}
}

func TestNativeRendererSafelyHandlesNonBMPText(t *testing.T) {
	// A rune above 0xFFFF used to make fpdf index past its font width table and
	// panic while finalizing the PDF. Every text path must stay safe.
	document := Document{
		Title: "Título 😀",
		Metadata: []Field{
			{Label: "Autor 🚀", Value: "Ana 😀 Pérez"},
		},
		Blocks: []Block{
			{Kind: BlockParagraph, Spans: []Span{{Text: "Antes 😀 despues"}}},
			{Kind: BlockHeading, Level: 2, Spans: []Span{{Text: "Encabezado 🎉"}}},
			{Kind: BlockCode, Language: "cs", Spans: []Span{{Text: "public void M() { /* 😀 */ }", Code: true}}},
			{
				Kind: BlockTable,
				Rows: []TableRow{
					{Cells: []TableCell{{Header: true, Spans: []Span{{Text: "Col 😀"}}}}},
					{Cells: []TableCell{{Spans: []Span{{Text: "Celda 🚀"}}}}},
				},
			},
			{Kind: BlockImage, FileID: "missing", Alt: "Diagrama 😀"},
		},
	}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) {
		t.Fatal("expected PDF output")
	}
}

func BenchmarkNativeRenderer(b *testing.B) {
	renderer := NewNativeRenderer(DefaultStyles())
	document := Document{Title: "Benchmark", Blocks: make([]Block, 40)}
	for index := range document.Blocks {
		document.Blocks[index] = Block{
			Kind:  BlockParagraph,
			Spans: []Span{{Text: "Contenido de prueba con caracteres españoles áéíóú ñ."}},
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := renderer.Render(context.Background(), document); err != nil {
			b.Fatal(err)
		}
	}
}
