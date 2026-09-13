package setroletypepermission

import (
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	RoleID       uuid.UUID
	TypeID       uuid.UUID
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}
