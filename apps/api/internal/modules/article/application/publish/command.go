package publish

import (
	"encoding/json"
	"uuid"
)

type Command struct {
	ActorID       uuid.UUID
	ArticleID     uuid.UUID
	Title         string
	ContentJSON   json.RawMessage
	ContentText   string
	HasContent    bool
	BaseVersionID *uuid.UUID
	BaseRevision  *int64
}
