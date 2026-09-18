package setuserlevelpermission

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Command struct {
	ActorID      uuid.UUID
	UserID       uuid.UUID
	LevelID      uuid.UUID
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}
