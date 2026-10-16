package pdf

import (
	"bytes"
	"context"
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

func TestIsTreeParagraph(t *testing.T) {
	tree := []Span{{Text: "📁 [A]\n└── 📁 [B]\n    └── 📄 c.sql\n"}}
	if !isTreeParagraph(tree) {
		t.Fatal("expected a tree paragraph")
	}
	mixed := []Span{{Text: "📁 [A]\nTexto normal"}}
	if isTreeParagraph(mixed) {
		t.Fatal("mixed content must not be treated as a tree")
	}
	if isTreeParagraph([]Span{{Text: "Solo texto"}}) {
		t.Fatal("plain paragraph must not be a tree")
	}
}

func TestNativeRendererRendersFileTreeWithoutPanic(t *testing.T) {
	document := Document{Title: "Esquema", Blocks: []Block{
		{
			Kind: BlockParagraph,
			Spans: []Span{{Text: "📁 [Base de Datos]\n" +
				"└── 📁 [Módulo]\n" +
				"    └── 📁 [Tipo de Objeto]\n" +
				"        └── 📄 sp_generar_asiento.sql"}},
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
}
