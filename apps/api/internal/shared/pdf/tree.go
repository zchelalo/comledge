package pdf

import "strings"

const (
	folderRune = '📁'
	fileRune   = '📄'
)

// isTreeConnector reports whether the rune belongs to the box-drawing set used
// to link a folder tree.
func isTreeConnector(character rune) bool {
	switch character {
	case '│', '├', '└', '─':
		return true
	}
	return false
}

// isTreeLine reports whether a line looks like a file-tree row: it starts with a
// folder/document icon or with connectors leading to one. Ordinary paragraphs
// keep the default renderer.
func isTreeLine(line string) bool {
	trimmed := strings.TrimLeft(line, " \t\u00a0")
	if trimmed == "" {
		return false
	}
	for _, character := range trimmed {
		if character == folderRune || character == fileRune {
			return true
		}
		if !isTreeConnector(character) && character != ' ' {
			return false
		}
	}
	return false
}

// isTreeParagraph reports whether every non-empty line is a tree row.
func isTreeParagraph(spans []Span) bool {
	sawLine := false
	for _, line := range strings.Split(plainSpans(spans), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if !isTreeLine(line) {
			return false
		}
		sawLine = true
	}
	return sawLine
}

// leadingSpaces counts the indentation before the first visible rune. Tabs count
// as four columns and non-breaking spaces as one, so both render deterministically.
func leadingSpaces(raw string) int {
	count := 0
	for _, character := range raw {
		switch character {
		case ' ':
			count++
		case '\t':
			count += 4
		case '\u00a0':
			count++
		default:
			return count
		}
	}
	return count
}

func (state *renderState) treeParagraph(spans []Span) {
	for _, line := range strings.Split(plainSpans(spans), "\n") {
		state.treeLine(line)
	}
	state.pdf.Ln(2)
}

// treeLine draws one file-tree row, preserving its horizontal indentation and
// drawing the folder/document icons as vectors instead of unsupported runes.
func (state *renderState) treeLine(raw string) {
	lineHeight := state.styles.BodySize * 0.48
	trimmed := strings.TrimLeft(raw, " \t\u00a0")
	if trimmed == "" {
		state.pdf.Ln(lineHeight)
		return
	}

	state.setFont(Span{}, state.styles.BodySize)
	maxIndent := state.width - 2*state.styles.Margin - 20
	indent := min(
		float64(leadingSpaces(raw))*state.pdf.GetStringWidth(" "),
		maxIndent,
	)

	runes := []rune(trimmed)
	iconIndex := -1
	iconKind := byte(0)
	for index, character := range runes {
		if character == folderRune {
			iconIndex, iconKind = index, 'd'
			break
		}
		if character == fileRune {
			iconIndex, iconKind = index, 'f'
			break
		}
	}
	connector := ""
	label := trimmed
	if iconIndex >= 0 {
		connector = string(runes[:iconIndex])
		label = string(runes[iconIndex+1:])
	}

	state.ensureSpace(lineHeight)
	x := state.styles.Margin + indent
	state.pdf.SetX(x)
	if connector != "" {
		width := state.pdf.GetStringWidth(connector)
		state.pdf.CellFormat(width, lineHeight, connector, "", 0, "L", false, 0, "")
		x += width
	}
	if iconKind != 0 {
		size := state.styles.BodySize * 0.42
		state.drawTreeIcon(iconKind, x, state.pdf.GetY()+(lineHeight-size)/2, size)
		x += size + 0.9
	}
	state.setFont(Span{}, state.styles.BodySize)
	if label == "" {
		state.pdf.Ln(lineHeight + 1.5)
		return
	}
	state.spans([]Span{{Text: label}}, x, state.styles.BodySize, "")
}

func (state *renderState) drawTreeIcon(kind byte, x, y, size float64) {
	state.pdf.SetLineWidth(0.18)
	if kind == 'd' {
		state.pdf.SetFillColor(214, 158, 46)
		state.pdf.SetDrawColor(178, 126, 25)
		state.pdf.Rect(x, y, size*0.42, size*0.2, "F")
		state.pdf.Rect(x, y+size*0.16, size, size*0.74, "F")
	} else {
		state.pdf.SetFillColor(244, 243, 241)
		state.pdf.SetDrawColor(120, 118, 114)
		state.pdf.Rect(x, y, size*0.76, size, "DF")
		state.pdf.Line(x+size*0.5, y, x+size*0.76, y+size*0.26)
		state.pdf.Line(x+size*0.14, y+size*0.52, x+size*0.62, y+size*0.52)
		state.pdf.Line(x+size*0.14, y+size*0.72, x+size*0.62, y+size*0.72)
	}
	state.pdf.SetLineWidth(0.2)
}
