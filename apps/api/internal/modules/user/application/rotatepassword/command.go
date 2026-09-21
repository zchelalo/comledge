package rotatepassword

import "uuid"

type Command struct {
	ActorID uuid.UUID
	UserID  uuid.UUID
}
