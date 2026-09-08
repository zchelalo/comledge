package meta

type Meta struct {
	NextCursor string `json:"next_cursor,omitempty"`
	PrevCursor string `json:"prev_cursor,omitempty"`
	PageSize   int32  `json:"page_size"`
}

func New(nextCursor, prevCursor string, pageSize int32) *Meta {
	return &Meta{NextCursor: nextCursor, PrevCursor: prevCursor, PageSize: pageSize}
}
