package removerolepermission

import "uuid"

type Command struct {
	ActorID      uuid.UUID
	RoleID       uuid.UUID
	PermissionID uuid.UUID
}
