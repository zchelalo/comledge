package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type UserStore interface {
	CountAll(ctx context.Context) (int64, error)
	ByID(ctx context.Context, id domain.UserID) (domain.User, error)
	ByIDIncludingDeleted(ctx context.Context, id domain.UserID) (domain.User, error)
	ByIDForUpdate(ctx context.Context, id domain.UserID) (domain.User, error)
	ByIDForUpdateIncludingDeleted(ctx context.Context, id domain.UserID) (domain.User, error)
	ByEmail(ctx context.Context, email domain.Email) (domain.User, error)
	ByEmailIncludingDeleted(ctx context.Context, email domain.Email) (domain.User, error)
	Create(ctx context.Context, user domain.User, passwordHash string) error
	Update(ctx context.Context, user domain.User) error
	UpdatePassword(ctx context.Context, id domain.UserID, passwordHash string, now time.Time) error
	List(
		ctx context.Context,
		search, cursor, status string,
		limit int32,
	) ([]domain.User, string, string, error)
}
