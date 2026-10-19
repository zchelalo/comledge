package changepassword

import "uuid"

type Command struct {
	AccountID       uuid.UUID
	CurrentPassword string
	NewPassword     string
}
