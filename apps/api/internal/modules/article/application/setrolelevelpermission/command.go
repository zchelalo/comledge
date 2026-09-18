package setrolelevelpermission

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Command struct {
	ActorID      uuid.UUID
	RoleID       uuid.UUID
	LevelID      uuid.UUID
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}
