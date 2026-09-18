package exportadapter

import (
	"encoding/json"
	"errors"
	"strings"
	"uuid"

	sharedpdf "github.com/zchelalo/comledge/apps/api/internal/shared/pdf"
)

var errInvalidTipTapDocument = errors.New("invalid TipTap document")

type tipTapNode struct {
	Type    string                     `json:"type"`
	Text    string                     `json:"text"`
	Attrs   map[string]json.RawMessage `json:"attrs"`
	Marks   []tipTapMark               `json:"marks"`
	Content []tipTapNode               `json:"content"`
}

type tipTapMark struct {
	Type  string                     `json:"type"`
	Attrs map[string]json.RawMessage `json:"attrs"`
}

func parseTipTap(raw json.RawMessage) ([]sharedpdf.Block, error) {
	var root tipTapNode
	if len(raw) == 0 || json.Unmarshal(raw, &root) != nil || root.Type != "doc" {
		return nil, errInvalidTipTapDocument
	}
	return parseBlocks(root.Content), nil
}

func parseBlocks(nodes []tipTapNode) []sharedpdf.Block {
	blocks := make([]sharedpdf.Block, 0, len(nodes))
	for _, node := range nodes {
		switch node.Type {
		case "paragraph":
			blocks = append(blocks, sharedpdf.Block{Kind: sharedpdf.BlockParagraph, Spans: parseSpans(node.Content)})
		case "heading":
			blocks = append(
				blocks,
				sharedpdf.Block{
					Kind:  sharedpdf.BlockHeading,
					Level: intAttr(node.Attrs, "level", 1),
					Spans: parseSpans(node.Content),
				},
			)
		case "bulletList", "orderedList", "taskList":
			blocks = append(blocks, parseList(node))
		case "blockquote":
			blocks = append(
				blocks,
				sharedpdf.Block{Kind: sharedpdf.BlockBlockquote, Spans: descendantSpans(node.Content)},
			)
		case "codeBlock":
			blocks = append(
				blocks,
				sharedpdf.Block{
					Kind:     sharedpdf.BlockCode,
					Language: stringAttr(node.Attrs, "language"),
					Spans:    []sharedpdf.Span{{Text: descendantText(node.Content), Code: true}},
				},
			)
		case "horizontalRule":
			blocks = append(blocks, sharedpdf.Block{Kind: sharedpdf.BlockHorizontalRule})
		case "table":
			blocks = append(blocks, parseTable(node))
		case "image":
			blocks = append(
				blocks,
				sharedpdf.Block{
					Kind:   sharedpdf.BlockImage,
					Source: safeImageURL(stringAttr(node.Attrs, "src")),
					Alt:    stringAttr(node.Attrs, "alt"),
					FileID: fileIDAttr(node.Attrs),
				},
			)
		default:
			blocks = append(blocks, parseBlocks(node.Content)...)
		}
	}
	return blocks
}

func parseList(node tipTapNode) sharedpdf.Block {
	kind := sharedpdf.BlockBulletList
	if node.Type == "orderedList" {
		kind = sharedpdf.BlockOrderedList
	} else if node.Type == "taskList" {
		kind = sharedpdf.BlockTaskList
	}
	items := make([]sharedpdf.ListItem, 0, len(node.Content))
	for _, child := range node.Content {
		item := sharedpdf.ListItem{Spans: descendantSpans(child.Content)}
		if child.Type == "taskItem" {
			checked := boolAttr(child.Attrs, "checked")
			item.Checked = &checked
		}
		items = append(items, item)
	}
	return sharedpdf.Block{Kind: kind, Items: items}
}

func parseTable(node tipTapNode) sharedpdf.Block {
	rows := make([]sharedpdf.TableRow, 0, len(node.Content))
	for _, rowNode := range node.Content {
		if rowNode.Type != "tableRow" {
			continue
		}
		row := sharedpdf.TableRow{Cells: make([]sharedpdf.TableCell, 0, len(rowNode.Content))}
		for _, cellNode := range rowNode.Content {
			if cellNode.Type != "tableCell" && cellNode.Type != "tableHeader" {
				continue
			}
			row.Cells = append(
				row.Cells,
				sharedpdf.TableCell{Header: cellNode.Type == "tableHeader", Spans: descendantSpans(cellNode.Content)},
			)
		}
		rows = append(rows, row)
	}
	return sharedpdf.Block{Kind: sharedpdf.BlockTable, Rows: rows}
}

func parseSpans(nodes []tipTapNode) []sharedpdf.Span {
	spans := make([]sharedpdf.Span, 0, len(nodes))
	for _, node := range nodes {
		if node.Type == "hardBreak" {
			spans = append(spans, sharedpdf.Span{Text: "\n"})
			continue
		}
		if node.Type != "text" {
			spans = append(spans, descendantSpans(node.Content)...)
			continue
		}
		span := sharedpdf.Span{Text: node.Text}
		for _, mark := range node.Marks {
			switch mark.Type {
			case "bold":
				span.Bold = true
			case "italic":
				span.Italic = true
			case "underline":
				span.Underline = true
			case "strike":
				span.Strike = true
			case "code":
				span.Code = true
			case "highlight":
				span.Highlight = stringAttr(mark.Attrs, "color")
				if span.Highlight == "" {
					span.Highlight = "yellow"
				}
			case "link":
				span.Link = safeURL(stringAttr(mark.Attrs, "href"))
			}
		}
		spans = append(spans, span)
	}
	return spans
}

func descendantSpans(nodes []tipTapNode) []sharedpdf.Span {
	spans := make([]sharedpdf.Span, 0)
	for _, node := range nodes {
		if node.Type == "text" || node.Type == "hardBreak" {
			spans = append(spans, parseSpans([]tipTapNode{node})...)
			continue
		}
		child := descendantSpans(node.Content)
		if len(spans) > 0 && len(child) > 0 && spans[len(spans)-1].Text != "\n" {
			spans = append(spans, sharedpdf.Span{Text: "\n"})
		}
		spans = append(spans, child...)
	}
	return spans
}

func descendantText(nodes []tipTapNode) string {
	spans := descendantSpans(nodes)
	var output strings.Builder
	for _, span := range spans {
		output.WriteString(span.Text)
	}
	return output.String()
}

func stringAttr(attrs map[string]json.RawMessage, key string) string {
	var value string
	_ = json.Unmarshal(attrs[key], &value)
	return value
}

func intAttr(attrs map[string]json.RawMessage, key string, fallback int) int {
	var value int
	if json.Unmarshal(attrs[key], &value) != nil {
		return fallback
	}
	return value
}

func boolAttr(attrs map[string]json.RawMessage, key string) bool {
	var value bool
	_ = json.Unmarshal(attrs[key], &value)
	return value
}

func safeURL(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	for _, prefix := range []string{"http://", "https://", "mailto:", "tel:"} {
		if strings.HasPrefix(lower, prefix) {
			return value
		}
	}
	return ""
}

func safeImageURL(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return value
	}
	return ""
}

func fileIDAttr(attrs map[string]json.RawMessage) string {
	value := stringAttr(attrs, "file_id")
	if _, err := uuid.Parse(value); err != nil {
		return ""
	}
	return value
}
