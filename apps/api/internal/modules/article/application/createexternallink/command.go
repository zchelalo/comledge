package createexternallink

import "uuid"

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	Label     string
	URL       string
}
