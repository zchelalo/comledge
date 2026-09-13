package removepermission

import "uuid"

type Command struct {
	ActorID      uuid.UUID
	UserID       uuid.UUID
	PermissionID uuid.UUID
}
