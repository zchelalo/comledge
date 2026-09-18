package setrolepermission

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type Command struct {
	ActorID      uuid.UUID
	ArticleID    uuid.UUID
	RoleID       uuid.UUID
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}
