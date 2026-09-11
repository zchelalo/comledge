package listbyentity

import "uuid"

type Command struct {
	ActorID    uuid.UUID
	EntityType string
	EntityID   uuid.UUID
	Cursor     string
	Limit      int32
}
