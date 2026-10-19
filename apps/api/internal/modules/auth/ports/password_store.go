package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
)

type PasswordStore interface {
	ByIDForUpdate(ctx context.Context, id domain.AccountID) (domain.Account, error)
	UpdatePassword(ctx context.Context, id domain.AccountID, passwordHash string, now time.Time) error
}

type LoginStore interface {
	ByEmail(ctx context.Context, email domain.Email) (domain.Account, error)
	ByEmailForUpdate(ctx context.Context, email domain.Email) (domain.Account, error)
}

type RefreshAccountStore interface {
	ByIDForUpdate(ctx context.Context, id domain.AccountID) (domain.Account, error)
}
