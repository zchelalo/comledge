package ports

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

// ErrCreationAttemptNotFound reports that a reservation was acquired but the
// stored attempt could not be read back. It is an internal inconsistency, not
// a missing client resource.
var ErrCreationAttemptNotFound = apperror.New(
	apperror.Internal,
	"creation_attempt_not_found",
	"the reserved creation attempt could not be loaded",
)

type CreationAttempt struct {
	ID        uuid.UUID
	ActorID   uuid.UUID
	Key       uuid.UUID
	BodyHash  string
	ArticleID uuid.UUID
	VersionID uuid.UUID
	// ResultSnapshot is the immutable JSON encoding of the original creation
	// result. It is nil for attempts persisted before the snapshot existed.
	ResultSnapshot []byte
}

type CreationAttemptStore interface {
	Reserve(ctx context.Context, attempt CreationAttempt) (bool, error)
	SetResultSnapshot(
		ctx context.Context,
		actorID uuid.UUID,
		key uuid.UUID,
		snapshot []byte,
	) error
	ByActorAndKey(
		ctx context.Context,
		actorID uuid.UUID,
		key uuid.UUID,
	) (CreationAttempt, error)
}
