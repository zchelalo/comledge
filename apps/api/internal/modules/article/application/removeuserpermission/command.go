package removeuserpermission

import "uuid"

type Command struct {
	ActorID      uuid.UUID
	ArticleID    uuid.UUID
	UserID       uuid.UUID
	PermissionID uuid.UUID
}
