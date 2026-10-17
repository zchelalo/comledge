package pdf

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestIsTreeLine(t *testing.T) {
	cases := map[string]bool{
		"📁 [Base de Datos] (e.g., COFI_DFL)": true,
		"└── 📁 [Módulo] (e.g., ACCOUNTING)":  true,
		"    └── 📄 sp_generar_asiento.sql":   true,
		"\u00a0\u00a0📄 archivo.sql":          true,
		"─ separador sin icono":              false,
		"Prefiero 📁 sobre 📄":                 false,
		"Hola mundo":                         false,
		"":                                   false,
	}
	for line, expected := range cases {
		if got := isTreeLine(line); got != expected {
			t.Errorf("isTreeLine(%q) = %v, want %v", line, got, expected)
		}
	}
}

func TestLeadingSpaces(t *testing.T) {
	cases := map[string]int{
		"    abc":       4,
		"\t x":          5,
		"\u00a0\u00a0x": 2,
		"x":             0,
		"":              0,
	}
	for line, expected := range cases {
		if got := leadingSpaces(line); got != expected {
			t.Errorf("leadingSpaces(%q) = %d, want %d", line, got, expected)
		}
	}
}

func TestSplitSpanLinesPreservesMarks(t *testing.T) {
	lines := splitSpanLines([]Span{
		{Text: "Introducción", Bold: true},
		{Text: "\n"},
		{Text: "📁 [Base]", Link: "https://example.com/folder"},
	})
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2", len(lines))
	}
	if !lines[0][0].Bold {
		t.Fatal("first line lost its bold mark")
	}
	if lines[1][0].Link != "https://example.com/folder" {
		t.Fatalf("second line lost its link: %#v", lines[1])
	}
}

func TestHasTreeLines(t *testing.T) {
	mixed := splitSpanLines([]Span{{Text: "La estructura es:\n📁 [A]\n    └── 📄 b.sql"}})
	if !hasTreeLines(mixed) {
		t.Fatal("expected a tree line")
	}
	plain := splitSpanLines([]Span{{Text: "Solo texto\nmás texto"}})
	if hasTreeLines(plain) {
		t.Fatal("plain paragraph must not have tree lines")
	}
}

func TestTakeLeadingIndentPreservesMarks(t *testing.T) {
	count, rest := takeLeadingIndent([]Span{
		{Text: "    └── ", Bold: true},
		{Text: "📄 file.sql", Code: true},
	})
	if count != 4 {
		t.Fatalf("indent = %d, want 4", count)
	}
	if len(rest) != 2 || !rest[0].Bold || !rest[1].Code {
		t.Fatalf("marks lost: %#v", rest)
	}
}

func pdfStreams(data []byte) []string {
	streams := make([]string, 0)
	rest := data
	for {
		start := bytes.Index(rest, []byte("stream\n"))
		separator := len("stream\n")
		if start < 0 {
			start = bytes.Index(rest, []byte("stream\r\n"))
			separator = len("stream\r\n")
		}
		if start < 0 {
			break
		}
		start += separator
		end := bytes.Index(rest[start:], []byte("endstream"))
		if end < 0 {
			break
		}
		streams = append(streams, string(rest[start:start+end]))
		rest = rest[start+end+len("endstream"):]
	}
	return streams
}

func TestTreeRowKeepsIconAndLabelOnTheSamePage(t *testing.T) {
	cases := map[string]string{
		"root":      "📁 Carpeta",
		"connector": "    └── 📄 archivo.sql",
	}
	for name, line := range cases {
		t.Run(name, func(t *testing.T) {
			state := newRenderState(DefaultStyles(), "es")
			state.pdf.AddPage()
			state.pdf.SetY(state.height - state.styles.Margin - 1)
			state.treeLine([]Span{{Text: line}})
			if state.pdf.PageNo() != 2 {
				t.Fatalf("page = %d, want 2", state.pdf.PageNo())
			}

			state.pdf.SetCompression(false)
			var output bytes.Buffer
			if err := state.pdf.Output(&output); err != nil {
				t.Fatal(err)
			}

			labelStream := ""
			for _, stream := range pdfStreams(output.Bytes()) {
				if strings.Contains(stream, " BT") && strings.Contains(stream, "Tj") {
					labelStream = stream
				}
			}
			if labelStream == "" {
				t.Fatal("no text stream found")
			}
			if !strings.Contains(labelStream, " re") {
				t.Fatal("icon was drawn on a different page than its label")
			}
		})
	}
}

func TestNativeRendererRendersMixedTreeAndKeepsLinks(t *testing.T) {
	document := Document{Title: "Esquema", Blocks: []Block{
		{
			Kind: BlockParagraph,
			Spans: []Span{
				{Text: "La estructura es:"},
				{Text: "\n"},
				{Text: "📁 [Base de Datos]", Link: "https://example.com/folder"},
				{Text: "\n"},
				{Text: "    └── 📄 ", Code: true},
				{Text: "sp_generar_asiento.sql", Code: true},
			},
		},
		{Kind: BlockParagraph, Spans: []Span{{Text: "Texto normal después del árbol."}}},
	}}

	result, err := NewNativeRenderer(DefaultStyles()).Render(context.Background(), document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(result, []byte("%PDF")) {
		t.Fatal("expected a PDF document")
	}
	if !bytes.Contains(result, []byte("https://example.com/folder")) {
		t.Fatal("expected the folder link annotation in the PDF")
	}
}
