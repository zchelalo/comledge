package pdf

import (
	"strings"
	"unicode/utf8"
)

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
// folder/document icon or with connectors leading to one. Ordinary lines keep
// the default renderer.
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

// splitSpanLines splits spans on newlines while keeping every span mark on the
// fragment that belongs to each line.
func splitSpanLines(spans []Span) [][]Span {
	lines := make([][]Span, 1)
	for _, span := range spans {
		parts := strings.Split(span.Text, "\n")
		for index, part := range parts {
			if index > 0 {
				lines = append(lines, []Span{})
			}
			if part == "" {
				continue
			}
			clone := span
			clone.Text = part
			lines[len(lines)-1] = append(lines[len(lines)-1], clone)
		}
	}
	return lines
}

func lineHasTree(spans []Span) bool {
	return isTreeLine(plainSpans(spans))
}

func hasTreeLines(lines [][]Span) bool {
	for _, line := range lines {
		if lineHasTree(line) {
			return true
		}
	}
	return false
}

// takeLeadingIndent removes the whitespace before the first visible rune and
// returns both the column count and the remaining spans.
func takeLeadingIndent(spans []Span) (int, []Span) {
	count := 0
	rest := make([]Span, 0, len(spans))
	trimming := true
	for _, span := range spans {
		text := span.Text
		if trimming {
			index := 0
			for index < len(text) {
				character, size := utf8.DecodeRuneInString(text[index:])
				switch character {
				case ' ':
					count++
				case '\t':
					count += 4
				case '\u00a0':
					count++
				default:
					trimming = false
				}
				if !trimming {
					break
				}
				index += size
			}
			text = text[index:]
		}
		if text == "" {
			continue
		}
		clone := span
		clone.Text = text
		rest = append(rest, clone)
	}
	return count, rest
}

func firstTreeIcon(spans []Span) (rune, bool) {
	plain := plainSpans(spans)
	folder := strings.IndexRune(plain, folderRune)
	file := strings.IndexRune(plain, fileRune)
	switch {
	case folder >= 0 && (file < 0 || folder < file):
		return folderRune, true
	case file >= 0:
		return fileRune, true
	}
	return 0, false
}

// splitAtRune splits spans around the first occurrence of target, keeping the
// attributes of the span that holds the icon.
func splitAtRune(spans []Span, target rune) (before []Span, icon Span, after []Span, found bool) {
	before = make([]Span, 0, len(spans))
	after = make([]Span, 0, len(spans))
	for _, span := range spans {
		text := span.Text
		if found {
			if text != "" {
				after = append(after, span)
			}
			continue
		}
		index := strings.IndexRune(text, target)
		if index < 0 {
			if text != "" {
				before = append(before, span)
			}
			continue
		}
		if prefix := text[:index]; prefix != "" {
			clone := span
			clone.Text = prefix
			before = append(before, clone)
		}
		icon = span
		icon.Text = string(target)
		if suffix := text[index+utf8.RuneLen(target):]; suffix != "" {
			clone := span
			clone.Text = suffix
			after = append(after, clone)
		}
		found = true
	}
	return before, icon, after, found
}

// mixedParagraph renders each logical line of a paragraph: tree rows keep their
// indentation and vector icons, while ordinary lines use the normal text path.
func (state *renderState) mixedParagraph(lines [][]Span) {
	lineHeight := state.styles.BodySize * 0.48
	for _, line := range lines {
		if strings.TrimSpace(plainSpans(line)) == "" {
			state.pdf.Ln(lineHeight)
			continue
		}
		if lineHasTree(line) {
			state.treeLine(line)
			continue
		}
		state.spansLine(line, state.styles.Margin, state.styles.BodySize, "")
		state.pdf.Ln(lineHeight + 1.5)
	}
}

// treeLine draws one file-tree row, preserving its horizontal indentation and
// drawing the folder/document icons as vectors instead of unsupported runes.
func (state *renderState) treeLine(line []Span) {
	lineHeight := state.styles.BodySize * 0.48
	indent, rest := takeLeadingIndent(line)
	if strings.TrimSpace(plainSpans(rest)) == "" {
		state.pdf.Ln(lineHeight)
		return
	}

	// Reserve the whole row before drawing anything, so the connector, icon and
	// label always land on the same page.
	state.ensureSpace(lineHeight)
	state.setFont(Span{}, state.styles.BodySize)
	maxIndent := state.width - 2*state.styles.Margin - 20
	baseX := state.styles.Margin + min(
		float64(indent)*state.pdf.GetStringWidth(" "),
		maxIndent,
	)

	iconRune, ok := firstTreeIcon(rest)
	if !ok {
		state.spansLine(rest, baseX, state.styles.BodySize, "")
		state.pdf.Ln(lineHeight + 1.5)
		return
	}
	connector, icon, label, _ := splitAtRune(rest, iconRune)

	x := baseX
	if len(connector) > 0 {
		state.spansLine(connector, baseX, state.styles.BodySize, "")
		x = state.pdf.GetX()
	}

	size := state.styles.BodySize * 0.42
	iconX := x
	iconY := state.pdf.GetY() + (lineHeight-size)/2
	if iconRune == folderRune {
		state.drawTreeIcon('d', iconX, iconY, size)
	} else {
		state.drawTreeIcon('f', iconX, iconY, size)
	}
	if link := safeLink(icon.Link); link != "" {
		state.pdf.LinkString(iconX, iconY, size+0.9, lineHeight, link)
	}
	x += size + 0.9

	state.setFont(Span{}, state.styles.BodySize)
	if strings.TrimSpace(plainSpans(label)) == "" {
		state.pdf.Ln(lineHeight + 1.5)
		return
	}
	state.spansLine(label, x, state.styles.BodySize, "")
	state.pdf.Ln(lineHeight + 1.5)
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
