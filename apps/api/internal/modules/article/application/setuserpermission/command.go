package setuserpermission

import (
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type Command struct {
	ActorID      uuid.UUID
	ArticleID    uuid.UUID
	UserID       uuid.UUID
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}
