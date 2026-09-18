package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

func RenderMarkdown(document Document) []byte {
	var output bytes.Buffer
	if document.Title != "" {
		fmt.Fprintf(&output, "# %s\n\n", document.Title)
	}
	for _, field := range document.Metadata {
		fmt.Fprintf(&output, "**%s:** %s  \n", field.Label, field.Value)
	}
	if len(document.Metadata) > 0 {
		output.WriteByte('\n')
	}
	for _, block := range document.Blocks {
		renderMarkdownBlock(&output, block)
	}
	return bytes.TrimSpace(output.Bytes())
}

func renderMarkdownBlock(output *bytes.Buffer, block Block) {
	switch block.Kind {
	case BlockHeading:
		level := max(1, min(block.Level, 6))
		fmt.Fprintf(output, "%s %s\n\n", strings.Repeat("#", level), renderMarkdownSpans(block.Spans))
	case BlockParagraph:
		fmt.Fprintf(output, "%s\n\n", renderMarkdownSpans(block.Spans))
	case BlockBulletList, BlockOrderedList, BlockTaskList:
		for index, item := range block.Items {
			prefix := "- "
			if block.Kind == BlockOrderedList {
				prefix = fmt.Sprintf("%d. ", index+1)
			} else if block.Kind == BlockTaskList {
				checked := " "
				if item.Checked != nil && *item.Checked {
					checked = "x"
				}
				prefix = "- [" + checked + "] "
			}
			fmt.Fprintf(output, "%s%s\n", prefix, renderMarkdownSpans(item.Spans))
		}
		output.WriteByte('\n')
	case BlockBlockquote:
		for _, line := range strings.Split(renderMarkdownSpans(block.Spans), "\n") {
			fmt.Fprintf(output, "> %s\n", line)
		}
		output.WriteByte('\n')
	case BlockCode:
		fmt.Fprintf(output, "```%s\n%s\n```\n\n", block.Language, plainSpans(block.Spans))
	case BlockHorizontalRule:
		output.WriteString("---\n\n")
	case BlockTable:
		renderMarkdownTable(output, block.Rows)
	case BlockImage:
		source := block.Source
		if block.FileID != "" {
			source = "file:" + block.FileID
		}
		fmt.Fprintf(output, "![%s](%s)\n\n", escapeMarkdown(block.Alt), source)
	}
}

func renderMarkdownSpans(spans []Span) string {
	var output strings.Builder
	for _, span := range spans {
		text := escapeMarkdown(span.Text)
		if span.Code {
			text = "`" + strings.ReplaceAll(span.Text, "`", "\\`") + "`"
		}
		if span.Bold {
			text = "**" + text + "**"
		}
		if span.Italic {
			text = "*" + text + "*"
		}
		if span.Strike {
			text = "~~" + text + "~~"
		}
		if span.Underline {
			text = "<u>" + text + "</u>"
		}
		if span.Highlight != "" {
			text = "==" + text + "=="
		}
		if span.Link != "" {
			text = "[" + text + "](" + span.Link + ")"
		}
		output.WriteString(text)
	}
	return output.String()
}

func renderMarkdownTable(output *bytes.Buffer, rows []TableRow) {
	if len(rows) == 0 || len(rows[0].Cells) == 0 {
		return
	}
	for rowIndex, row := range rows {
		output.WriteString("| ")
		for _, cell := range row.Cells {
			output.WriteString(strings.ReplaceAll(renderMarkdownSpans(cell.Spans), "|", "\\|"))
			output.WriteString(" | ")
		}
		output.WriteByte('\n')
		if rowIndex == 0 {
			output.WriteString("| ")
			for range row.Cells {
				output.WriteString("--- | ")
			}
			output.WriteByte('\n')
		}
	}
	output.WriteByte('\n')
}

func plainSpans(spans []Span) string {
	var output strings.Builder
	for _, span := range spans {
		output.WriteString(span.Text)
	}
	return output.String()
}

func escapeMarkdown(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]")
	return replacer.Replace(value)
}
