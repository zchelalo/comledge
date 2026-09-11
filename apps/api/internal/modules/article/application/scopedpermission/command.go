package scopedpermission

import (
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type Command struct {
	ActorID, UserID, RoleID, ScopeID, PermissionID uuid.UUID
	Effect                                         enums.PermissionEffect
}
type RemoveCommand struct{ ActorID, UserID, RoleID, ScopeID, PermissionID uuid.UUID }
