package getrole

import "uuid"

type Command struct {
	ActorID uuid.UUID
	RoleID  uuid.UUID
}
