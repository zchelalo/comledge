package pdf

import (
	"bytes"
	"context"
	"fmt"
	"strings"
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

// pdfScreenMMPerPixel renders images at their natural size assuming the common
// 96 px/inch screen density, so a small image stays small instead of being
// stretched to the full printable width.
const pdfScreenMMPerPixel = 25.4 / 96.0

func safeLink(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:"} {
		if strings.HasPrefix(lower, prefix) {
			return value
		}
	}
	return ""
}
