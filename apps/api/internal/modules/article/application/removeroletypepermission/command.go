package removeroletypepermission

import (
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	RoleID       uuid.UUID
	TypeID       uuid.UUID
	PermissionID uuid.UUID
}
