package role

import "uuid"

type CreateCommand struct {
	ActorID                uuid.UUID
	Key, Name, Description string
}
type UpdateCommand struct {
	ActorID, RoleID        uuid.UUID
	Key, Name, Description string
}

type DeleteCommand struct {
	ActorID uuid.UUID
	RoleID  uuid.UUID
}
