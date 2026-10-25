package listexternallinks

import "uuid"

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	Cursor    string
	Limit     int32
}
