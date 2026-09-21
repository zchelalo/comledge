package create

import (
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

const MaxAssignments = 32

type Grant struct {
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}

type Command struct {
	ActorID        uuid.UUID
	Email          string
	FirstName      string
	SecondName     string
	FirstLastName  string
	SecondLastName string
	RoleIDs        []uuid.UUID
	Grants         []Grant
}
