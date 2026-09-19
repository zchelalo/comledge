package pdf

type Document struct {
	Title    string
	Language string
	Metadata []Field
	Blocks   []Block
}

type Field struct {
	Label string
	Value string
}

type BlockKind string

const (
	BlockParagraph      BlockKind = "paragraph"
	BlockHeading        BlockKind = "heading"
	BlockBulletList     BlockKind = "bullet_list"
	BlockOrderedList    BlockKind = "ordered_list"
	BlockTaskList       BlockKind = "task_list"
	BlockBlockquote     BlockKind = "blockquote"
	BlockCode           BlockKind = "code"
	BlockHorizontalRule BlockKind = "horizontal_rule"
	BlockTable          BlockKind = "table"
	BlockImage          BlockKind = "image"
)

type Block struct {
	Kind      BlockKind
	Level     int
	Spans     []Span
	Items     []ListItem
	Rows      []TableRow
	Language  string
	Source    string
	Alt       string
	FileID    string
	ImageData []byte
	ImageType string
}

type Span struct {
	Text      string
	Bold      bool
	Italic    bool
	Underline bool
	Strike    bool
	Code      bool
	Highlight string
	Link      string
}

type ListItem struct {
	Spans   []Span
	Checked *bool
}

type TableRow struct {
	Cells []TableCell
}

type TableCell struct {
	Header bool
	Spans  []Span
}
