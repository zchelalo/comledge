package removerolepermission

import "uuid"

type Command struct {
	ActorID      uuid.UUID
	ArticleID    uuid.UUID
	RoleID       uuid.UUID
	PermissionID uuid.UUID
}
