package deletefile

import "uuid"

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	FileID    uuid.UUID
}
