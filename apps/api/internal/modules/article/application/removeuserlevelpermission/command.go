package removeuserlevelpermission

import (
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	UserID       uuid.UUID
	LevelID      uuid.UUID
	PermissionID uuid.UUID
}
