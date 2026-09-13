package removeusertypepermission

import (
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	UserID       uuid.UUID
	TypeID       uuid.UUID
	PermissionID uuid.UUID
}
