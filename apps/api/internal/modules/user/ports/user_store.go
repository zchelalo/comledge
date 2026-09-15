package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type UserStore interface {
	ByID(ctx context.Context, id domain.UserID) (domain.User, error)
	ByIDForUpdate(ctx context.Context, id domain.UserID) (domain.User, error)
	ByEmail(ctx context.Context, email domain.Email) (domain.User, error)
	Update(ctx context.Context, user domain.User) error
	List(ctx context.Context, search, cursor string, limit int32) ([]domain.User, string, string, error)
}
