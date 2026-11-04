package rename

import "uuid"

type Command struct {
	ActorID              uuid.UUID
	ArticleID            uuid.UUID
	Title                string
	Slug                 string
	BaseVersionID        *uuid.UUID
	BaseRevision         *int64
	BaseMetadataRevision *int64
}
