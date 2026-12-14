package pdf

import (
	"bytes"
	"image/jpeg"
	"image/png"

	"github.com/go-pdf/fpdf"
)

func (state *renderState) image(block Block) {
	pixelsWidth, pixelsHeight, ok := imagePixelSize(block.ImageData, block.ImageType)
	if !ok {
		state.imagePlaceholder(block.Alt, block.ImageType)
		return
	}
	name := "article-file-" + block.FileID
	options := fpdf.ImageOptions{ImageType: block.ImageType, ReadDpi: true}
	if state.pdf.GetImageInfo(name) == nil {
		// fpdf registers an image only after parsing it, so a repeated reference
		// reuses the stored entry instead of parsing the same bytes again.
		previous := state.pdf.Error()
		info := state.pdf.RegisterImageOptionsReader(name, options, bytes.NewReader(block.ImageData))
		if info == nil || state.pdf.Error() != nil {
			// An image Go decodes but fpdf rejects must leave a placeholder, not
			// abort the whole document. Only a failure raised by this attempt is
			// cleared; an earlier error still fails the render.
			if previous == nil {
				state.pdf.ClearError()
			}
			state.imagePlaceholder(block.Alt, block.ImageType)
			return
		}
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
