package setpermissions

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

const MaxGrants = 32

type Grant struct {
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}

type Command struct {
	ActorID uuid.UUID
	UserID  uuid.UUID
	Grants  []Grant
}
