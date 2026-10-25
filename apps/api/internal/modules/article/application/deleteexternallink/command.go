package deleteexternallink

import "uuid"

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	LinkID    uuid.UUID
}
