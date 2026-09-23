package getrolebykey

import "uuid"

type Command struct {
	ActorID uuid.UUID
	RoleKey string
}
