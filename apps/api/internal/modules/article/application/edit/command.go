package edit

import (
	"encoding/json"
	"uuid"
)

type Command struct {
	ActorID, ArticleID uuid.UUID
	Title              string
	ContentJSON        json.RawMessage
	ContentText        string
}
