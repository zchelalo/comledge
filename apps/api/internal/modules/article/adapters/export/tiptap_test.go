package exportadapter

import (
	"encoding/json"
	"strings"
	"testing"

	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
)

func TestParseTipTapMapsRichTextNodesAndMarks(t *testing.T) {
	raw := json.RawMessage(`{
  "type":"doc",
  "content":[
    {"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Título"}]},
    {"type":"paragraph","content":[
      {"type":"text","text":"Bold","marks":[{"type":"bold"}]},
      {"type":"text","text":" link","marks":[{"type":"link","attrs":{"href":"https://example.com"}}]},
      {"type":"text","text":" unsafe","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}
    ]},
    {"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Uno"}]}]}]},
	{"type":"table","content":[
	  {"type":"tableRow","content":[
	    {"type":"tableHeader","content":[
	      {"type":"paragraph","content":[{"type":"text","text":"Header"}]}
	    ]}
	  ]}
	]},
	{"type":"image","attrs":{"src":"https://example.com/image.png","alt":"Imagen","file_id":"00000000-0000-7000-8000-000000000123"}}
  ]
}`)

	blocks, err := parseTipTap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 5 || blocks[0].Kind != sharedpdf.BlockHeading || blocks[0].Level != 2 {
		t.Fatalf("blocks = %#v", blocks)
	}
	if !blocks[1].Spans[0].Bold || blocks[1].Spans[1].Link != "https://example.com" || blocks[1].Spans[2].Link != "" {
		t.Fatalf("paragraph spans = %#v", blocks[1].Spans)
	}
	if blocks[2].Kind != sharedpdf.BlockBulletList || len(blocks[2].Items) != 1 {
		t.Fatalf("list = %#v", blocks[2])
	}
	if blocks[3].Kind != sharedpdf.BlockTable || !blocks[3].Rows[0].Cells[0].Header {
		t.Fatalf("table = %#v", blocks[3])
	}
	if blocks[4].Kind != sharedpdf.BlockImage || blocks[4].Alt != "Imagen" ||
		blocks[4].Source != "https://example.com/image.png" ||
		blocks[4].FileID != "00000000-0000-7000-8000-000000000123" {
		t.Fatalf("image = %#v", blocks[4])
	}
}

func TestParseTipTapKeepsTreeIndentationAndHardBreaks(t *testing.T) {
	raw := json.RawMessage(`{"type":"doc","content":[{"type":"paragraph","content":[
		{"type":"text","text":"La estructura es:"},
		{"type":"hardBreak"},
		{"type":"text","text":"📁 [Base de Datos]","marks":[{"type":"link","attrs":{"href":"https://example.com/folder"}}]},
		{"type":"hardBreak"},
		{"type":"text","text":"    └── 📄 sp.sql","marks":[{"type":"code"}]}
	]}]}`)
	blocks, err := parseTipTap(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 1 || blocks[0].Kind != sharedpdf.BlockParagraph {
		t.Fatalf("blocks = %#v", blocks)
	}
	var text strings.Builder
	var hasLink, hasCode bool
	for _, span := range blocks[0].Spans {
		text.WriteString(span.Text)
		hasLink = hasLink || span.Link != ""
		hasCode = hasCode || span.Code
	}
	want := "La estructura es:\n📁 [Base de Datos]\n    └── 📄 sp.sql"
	if text.String() != want {
		t.Fatalf("text = %q, want %q", text.String(), want)
	}
	if !hasLink || !hasCode {
		t.Fatalf("marks lost: link=%v code=%v", hasLink, hasCode)
	}
}

func TestParseTipTapRejectsInvalidDocument(t *testing.T) {
	if _, err := parseTipTap(json.RawMessage(`{"type":"paragraph"}`)); err == nil {
		t.Fatal("expected invalid document error")
	}
}
