package listpermissions

import "uuid"

type Command struct {
	ActorID        uuid.UUID
	Search, Cursor string
	Limit          int32
}
