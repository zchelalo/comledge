package removerolelevelpermission

import (
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	RoleID       uuid.UUID
	LevelID      uuid.UUID
	PermissionID uuid.UUID
}
