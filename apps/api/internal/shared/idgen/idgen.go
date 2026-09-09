package idgen

import "uuid"

type Generator interface {
	NewUUID() uuid.UUID
}
