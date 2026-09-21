package list

import "uuid"

type Command struct {
	ActorID uuid.UUID
	Search  string
	Cursor  string
	Status  string
	Limit   int32
}
