package publish

import "uuid"

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
}
