package listpermissions

import "uuid"

type Command struct {
	ActorID uuid.UUID
	Search  string
	Cursor  string
	Limit   int32
}
