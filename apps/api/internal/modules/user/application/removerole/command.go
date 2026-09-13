package removerole

import "uuid"

type Command struct {
	ActorID uuid.UUID
	UserID  uuid.UUID
	RoleID  uuid.UUID
}
