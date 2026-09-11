package grant

import (
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type RoleCommand struct{ ActorID, UserID, RoleID uuid.UUID }
type PermissionCommand struct {
	ActorID, UserID, PermissionID uuid.UUID
	Effect                        enums.PermissionEffect
}
type RolePermissionCommand struct {
	ActorID, RoleID, PermissionID uuid.UUID
	Effect                        enums.PermissionEffect
}
