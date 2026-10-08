package requestupload

import "uuid"

type Command struct {
	ActorID      uuid.UUID
	ArticleID    uuid.UUID
	OriginalName string
	MimeType     string
	SizeBytes    int64
	InlineImage  bool
}
