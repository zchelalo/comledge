package getrole

import "uuid"

// Command carries the raw path identifier. A role is addressable by ID or key,
// and resolving that belongs to the use case rather than the transport.
type Command struct {
	ActorID    uuid.UUID
	Identifier string
}
