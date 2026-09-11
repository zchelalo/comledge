package permission

import (
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type UserCommand struct {
	ActorID, ArticleID, UserID, PermissionID uuid.UUID
	Effect                                   enums.PermissionEffect
}
type RoleCommand struct {
	ActorID, ArticleID, RoleID, PermissionID uuid.UUID
	Effect                                   enums.PermissionEffect
}

type RemoveUserCommand struct{ ActorID, ArticleID, UserID, PermissionID uuid.UUID }

type RemoveRoleCommand struct{ ActorID, ArticleID, RoleID, PermissionID uuid.UUID }
