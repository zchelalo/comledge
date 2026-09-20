package update

import "uuid"

type Command struct {
	ActorID        uuid.UUID
	UserID         uuid.UUID
	Email          *string
	FirstName      string
	SecondName     string
	FirstLastName  string
	SecondLastName string
}
