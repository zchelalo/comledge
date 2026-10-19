package ports

import (
	"context"
	"time"

	"uuid"
)

type SessionRevoker interface {
	RevokeAllForUser(ctx context.Context, userID uuid.UUID, now time.Time) error
}
