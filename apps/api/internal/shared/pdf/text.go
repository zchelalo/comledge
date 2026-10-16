package pdf

import "strings"

// maxFontRune is the highest code point fpdf can index in a font width table.
const maxFontRune = 0xFFFF

// sanitizeText replaces code points outside the Basic Multilingual Plane with
// the Unicode replacement character. fpdf sizes each font width table at
// 256*256 entries and indexes it by code point, so any rune above 0xFFFF makes
// it read past the table and panic while the document is finalized.
func sanitizeText(value string) string {
	if !strings.ContainsFunc(value, func(character rune) bool { return character > maxFontRune }) {
		return value
	}
	var builder strings.Builder
	builder.Grow(len(value))
	for _, character := range value {
		if character > maxFontRune {
			builder.WriteRune('\uFFFD')
			continue
		}
		builder.WriteRune(character)
	}
	return builder.String()
}
