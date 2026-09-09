package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
)

type CredentialStore interface {
	CreateAccount(ctx context.Context, account domain.Account) error
	ByEmail(ctx context.Context, email domain.Email) (domain.Account, error)
	ByID(ctx context.Context, id domain.AccountID) (domain.Account, error)
}
