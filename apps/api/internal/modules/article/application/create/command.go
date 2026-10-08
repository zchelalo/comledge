package create

import (
	"encoding/json"
	"uuid"
)

type Command struct {
	ActorID        uuid.UUID
	Slug           string
	ArticleTypeID  uuid.UUID
	ArticleLevelID uuid.UUID
	SectionID      *uuid.UUID
	Title          string
	ContentJSON    json.RawMessage
	ContentText    string
	IdempotencyKey *uuid.UUID
}
