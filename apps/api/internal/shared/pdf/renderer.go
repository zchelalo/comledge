package pdf

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"image/png"
	"strings"

	"github.com/go-pdf/fpdf"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

type Styles struct {
	Margin       float64
	BodySize     float64
	PrimaryColor Color
	TextColor    Color
	MutedColor   Color
}

type Color struct{ R, G, B int }

func DefaultStyles() Styles {
	return Styles{
		Margin:       18,
		BodySize:     10.5,
		PrimaryColor: Color{R: 15, G: 118, B: 110},
		TextColor:    Color{R: 31, G: 41, B: 55},
		MutedColor:   Color{R: 107, G: 114, B: 128},
	}
}

type NativeRenderer struct{ styles Styles }

func NewNativeRenderer(styles Styles) *NativeRenderer { return &NativeRenderer{styles: styles} }

func (renderer *NativeRenderer) Render(ctx context.Context, document Document) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state := newRenderState(renderer.styles, document.Language)
	state.pdf.AddPage()
	state.heading([]Span{{Text: document.Title, Bold: true}}, 1)
	state.metadata(document.Metadata)
	for _, block := range document.Blocks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := state.block(block); err != nil {
			return nil, err
		}
	}
	if err := state.pdf.Error(); err != nil {
		return nil, fmt.Errorf("render PDF: %w", err)
	}
	var output bytes.Buffer
	if err := state.pdf.Output(&output); err != nil {
		return nil, fmt.Errorf("write PDF: %w", err)
	}
	return output.Bytes(), nil
}

type renderState struct {
	pdf      *fpdf.Fpdf
	styles   Styles
	width    float64
	height   float64
	language string
}

func newRenderState(styles Styles, language string) *renderState {
	document := fpdf.New("P", "mm", "A4", "")
	document.AddUTF8FontFromBytes("Go", "", bytes.Clone(goregular.TTF))
	document.AddUTF8FontFromBytes("Go", "B", bytes.Clone(gobold.TTF))
	document.AddUTF8FontFromBytes("Go", "I", bytes.Clone(goitalic.TTF))
	document.AddUTF8FontFromBytes("Go", "BI", bytes.Clone(gobolditalic.TTF))
	document.AddUTF8FontFromBytes("GoMono", "", bytes.Clone(gomono.TTF))
	document.SetMargins(styles.Margin, styles.Margin, styles.Margin)
	document.SetAutoPageBreak(true, styles.Margin)
	width, height := document.GetPageSize()
	return &renderState{pdf: document, styles: styles, width: width, height: height, language: language}
}

func (state *renderState) block(block Block) error {
	switch block.Kind {
	case BlockParagraph:
		lines := splitSpanLines(block.Spans)
		if !hasTreeLines(lines) {
			state.spans(block.Spans, state.styles.Margin, state.styles.BodySize, "")
		} else {
			state.mixedParagraph(lines)
		}
	case BlockHeading:
		state.heading(block.Spans, block.Level)
	case BlockBulletList, BlockOrderedList, BlockTaskList:
		state.list(block)
	case BlockBlockquote:
		state.blockquote(block.Spans)
	case BlockCode:
		state.code(plainSpans(block.Spans))
	case BlockHorizontalRule:
		state.rule()
	case BlockTable:
		state.table(block.Rows)
	case BlockImage:
		state.image(block)
	default:
		return fmt.Errorf("render block: unsupported kind %q", block.Kind)
	}
	return state.pdf.Error()
}

func (state *renderState) metadata(fields []Field) {
	if len(fields) == 0 {
		return
	}
	state.ensureSpace(float64(len(fields))*6 + 3)
	const labelWidth = 32.0
	const lineHeight = 5.5
	valueWidth := state.width - 2*state.styles.Margin - labelWidth
	for _, field := range fields {
		x, y := state.styles.Margin, state.pdf.GetY()
		state.pdf.SetX(x)
		state.pdf.SetFont("Go", "B", 8.5)
		state.setColor(state.styles.MutedColor)
		state.pdf.CellFormat(labelWidth, lineHeight, sanitizeText(field.Label), "", 0, "L", false, 0, "")
		state.pdf.SetXY(x+labelWidth, y)
		state.pdf.SetFont("Go", "", 8.5)
		state.setColor(state.styles.TextColor)
		state.pdf.MultiCell(valueWidth, lineHeight, sanitizeText(field.Value), "", "L", false)
	}
	state.pdf.Ln(3)
}

func (state *renderState) heading(spans []Span, level int) {
	level = max(1, min(level, 4))
	sizes := []float64{20, 16, 13, 11.5}
	state.ensureSpace(sizes[level-1]*0.6 + 5)
	styled := make([]Span, len(spans))
	copy(styled, spans)
	for index := range styled {
		styled[index].Bold = true
	}
	state.spans(styled, state.styles.Margin, sizes[level-1], "")
}

func (state *renderState) spans(spans []Span, indent, size float64, prefix string) {
	state.spansLine(spans, indent, size, prefix)
	state.pdf.Ln(size*0.48 + 1.5)
}

// spansLine draws the spans without the trailing paragraph gap so callers that
// render line by line keep a single paragraph spacing.
func (state *renderState) spansLine(spans []Span, indent, size float64, prefix string) {
	lineHeight := size * 0.48
	state.ensureSpace(lineHeight)
	state.pdf.SetX(indent)
	if prefix != "" {
		state.setFont(Span{Bold: true}, size)
		state.pdf.CellFormat(state.pdf.GetStringWidth(prefix), lineHeight, prefix, "", 0, "L", false, 0, "")
	}
	lineStart := state.pdf.GetX()
	right := state.width - state.styles.Margin
	for _, span := range spans {
		parts := strings.Split(sanitizeText(span.Text), "\n")
		for partIndex, part := range parts {
			words := strings.Fields(part)
			for _, word := range words {
				state.setFont(span, size)
				text := word
				if state.pdf.GetX() > lineStart {
					text = " " + text
				}
				wordWidth := state.pdf.GetStringWidth(text)
				if state.pdf.GetX()+wordWidth > right && state.pdf.GetX() > lineStart {
					state.pdf.Ln(lineHeight)
					state.pdf.SetX(indent)
					lineStart = indent
					text = word
					wordWidth = state.pdf.GetStringWidth(text)
				}
				fill := span.Highlight != ""
				if fill {
					state.pdf.SetFillColor(254, 240, 138)
				}
				state.pdf.CellFormat(wordWidth, lineHeight, text, "", 0, "L", fill, 0, safeLink(span.Link))
			}
			if partIndex < len(parts)-1 {
				state.pdf.Ln(lineHeight)
				state.pdf.SetX(indent)
				lineStart = indent
			}
		}
	}
}

func (state *renderState) list(block Block) {
	for index, item := range block.Items {
		prefix := "• "
		if block.Kind == BlockOrderedList {
			prefix = fmt.Sprintf("%d. ", index+1)
		} else if block.Kind == BlockTaskList {
			prefix = "[ ] "
			if item.Checked != nil && *item.Checked {
				prefix = "[x] "
			}
		}
		state.spans(item.Spans, state.styles.Margin+5, state.styles.BodySize, prefix)
	}
}

func (state *renderState) blockquote(spans []Span) {
	y := state.pdf.GetY()
	state.pdf.SetDrawColor(state.styles.PrimaryColor.R, state.styles.PrimaryColor.G, state.styles.PrimaryColor.B)
	state.pdf.SetLineWidth(0.8)
	state.pdf.Line(state.styles.Margin+1, y, state.styles.Margin+1, y+7)
	state.spans(spans, state.styles.Margin+5, state.styles.BodySize, "")
}

func (state *renderState) code(value string) {
	state.pdf.SetFont("GoMono", "", 8.5)
	state.pdf.SetFillColor(243, 244, 246)
	state.setColor(state.styles.TextColor)
	state.pdf.MultiCell(0, 4.5, sanitizeText(value), "", "L", true)
	state.pdf.Ln(3)
}

func (state *renderState) rule() {
	state.ensureSpace(5)
	y := state.pdf.GetY() + 2
	state.pdf.SetDrawColor(209, 213, 219)
	state.pdf.Line(state.styles.Margin, y, state.width-state.styles.Margin, y)
	state.pdf.Ln(5)
}

func (state *renderState) table(rows []TableRow) {
	if len(rows) == 0 || len(rows[0].Cells) == 0 {
		return
	}
	columns := len(rows[0].Cells)
	cellWidth := (state.width - 2*state.styles.Margin) / float64(columns)
	lineHeight := 4.5
	for _, row := range rows {
		rowHeight := lineHeight + 3
		for _, cell := range row.Cells {
			state.setFont(Span{Bold: cell.Header}, 8.5)
			cellText := sanitizeText(plainSpans(cell.Spans))
			height := float64(max(1, len(state.pdf.SplitText(cellText, cellWidth-3))))*lineHeight + 3
			if height > rowHeight {
				rowHeight = height
			}
		}
		state.ensureSpace(rowHeight)
		x, y := state.styles.Margin, state.pdf.GetY()
		for _, cell := range row.Cells {
			state.pdf.SetXY(x, y)
			if cell.Header {
				state.pdf.SetFillColor(229, 231, 235)
				state.pdf.Rect(x, y, cellWidth, rowHeight, "DF")
			} else {
				state.pdf.Rect(x, y, cellWidth, rowHeight, "D")
			}
			state.setFont(Span{Bold: cell.Header}, 8.5)
			state.pdf.SetXY(x+1.5, y+1.5)
			state.pdf.MultiCell(cellWidth-3, lineHeight, sanitizeText(plainSpans(cell.Spans)), "", "L", false)
			x += cellWidth
		}
		state.pdf.SetXY(state.styles.Margin, y+rowHeight)
	}
	state.pdf.Ln(3)
}

// pdfScreenMMPerPixel renders images at their natural size assuming the common
// 96 px/inch screen density, so a small image stays small instead of being
// stretched to the full printable width.
const pdfScreenMMPerPixel = 25.4 / 96.0

func (state *renderState) image(block Block) {
	pixelsWidth, pixelsHeight, ok := imagePixelSize(block.ImageData, block.ImageType)
	if !ok {
		state.imagePlaceholder(block.Alt, block.ImageType)
		return
	}
	name := "article-file-" + block.FileID
	options := fpdf.ImageOptions{ImageType: block.ImageType, ReadDpi: true}
	info := state.pdf.RegisterImageOptionsReader(name, options, bytes.NewReader(block.ImageData))
	if info == nil || state.pdf.Error() != nil {
		return
	}
	width, height := fitImage(
		pixelsWidth,
		pixelsHeight,
		state.width-2*state.styles.Margin,
		100.0,
	)
	state.ensureSpace(height + 4)
	x, y := state.styles.Margin, state.pdf.GetY()
	state.pdf.ImageOptions(name, x, y, width, height, false, options, 0, "")
	state.pdf.SetY(y + height + 4)
}

// fitImage preserves the aspect ratio and never enlarges an image beyond its
// natural size; it only scales down to fit the printable width or the maximum
// height.
func fitImage(pixelsWidth, pixelsHeight int, maxWidth, maxHeight float64) (float64, float64) {
	width := float64(pixelsWidth) * pdfScreenMMPerPixel
	height := float64(pixelsHeight) * pdfScreenMMPerPixel
	if width > maxWidth {
		height *= maxWidth / width
		width = maxWidth
	}
	if height > maxHeight {
		width *= maxHeight / height
		height = maxHeight
	}
	return width, height
}

func imagePixelSize(data []byte, imageType string) (int, int, bool) {
	if len(data) == 0 {
		return 0, 0, false
	}
	switch imageType {
	case "png":
		decoded, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return 0, 0, false
		}
		bounds := decoded.Bounds()
		return bounds.Dx(), bounds.Dy(), true
	case "jpeg":
		decoded, err := jpeg.Decode(bytes.NewReader(data))
		if err != nil {
			return 0, 0, false
		}
		bounds := decoded.Bounds()
		return bounds.Dx(), bounds.Dy(), true
	default:
		return 0, 0, false
	}
}

func (state *renderState) imagePlaceholder(alt, imageType string) {
	label := "Image"
	if state.language == "es" {
		label = "Imagen"
	}
	if imageType == "pdf" {
		label = "PDF"
	}
	state.spans(
		[]Span{{Text: "[" + label + ": " + alt + "]", Italic: true}},
		state.styles.Margin,
		state.styles.BodySize,
		"",
	)
}

func (state *renderState) setFont(span Span, size float64) {
	family, style := "Go", ""
	if span.Code {
		family = "GoMono"
	} else {
		if span.Bold {
			style += "B"
		}
		if span.Italic {
			style += "I"
		}
	}
	if span.Underline {
		style += "U"
	}
	if span.Strike {
		style += "S"
	}
	state.pdf.SetFont(family, style, size)
	state.setColor(state.styles.TextColor)
	if span.Link != "" {
		state.pdf.SetTextColor(state.styles.PrimaryColor.R, state.styles.PrimaryColor.G, state.styles.PrimaryColor.B)
	}
}

func (state *renderState) ensureSpace(height float64) {
	if state.pdf.GetY()+height > state.height-state.styles.Margin {
		state.pdf.AddPage()
	}
}

func (state *renderState) setColor(color Color) { state.pdf.SetTextColor(color.R, color.G, color.B) }

func safeLink(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:"} {
		if strings.HasPrefix(lower, prefix) {
			return value
		}
	}
	return ""
}
