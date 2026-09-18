package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	"github.com/zchelalo/comledge/apps/api/internal/db/sqlc/auth"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type credentialQueries interface {
	CreateAccount(context.Context, authdb.CreateAccountParams) error
	GetAccountByEmail(context.Context, string) (authdb.User, error)
	GetAccountByID(context.Context, uuid.UUID) (authdb.User, error)
}

type CredentialRepository struct{ q credentialQueries }

func NewCredentialRepository(db authdb.DBTX) *CredentialRepository {
	return &CredentialRepository{q: authdb.New(tx.NewContextDBTX(db))}
}

var _ ports.CredentialStore = (*CredentialRepository)(nil)

func (r *CredentialRepository) CreateAccount(ctx context.Context, a domain.Account) error {
	err := r.q.CreateAccount(
		ctx,
		authdb.CreateAccountParams{
			ID:           a.ID().UUID(),
			Email:        a.Email().String(),
			PasswordHash: a.PasswordHash().String(),
			CreatedAt:    ts(a.CreatedAt()),
			UpdatedAt:    ts(a.UpdatedAt()),
			DeletedAt:    nullableTS(a.DeletedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("auth.CredentialRepository.CreateAccount", err)
	}
	return nil
}

func (r *CredentialRepository) ByEmail(ctx context.Context, email domain.Email) (domain.Account, error) {
	v, err := r.q.GetAccountByEmail(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, ports.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, pgerrors.Map("auth.CredentialRepository.ByEmail", err)
	}
	a, err := accountFromRow(v)
	if err != nil {
		return domain.Account{}, apperror.ErrMapping.At("auth.CredentialRepository.ByEmail").Because(err)
	}
	return a, nil
}

func (r *CredentialRepository) ByID(ctx context.Context, id domain.AccountID) (domain.Account, error) {
	v, err := r.q.GetAccountByID(ctx, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, ports.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, pgerrors.Map("auth.CredentialRepository.ByID", err)
	}
	a, err := accountFromRow(v)
	if err != nil {
		return domain.Account{}, apperror.ErrMapping.At("auth.CredentialRepository.ByID").Because(err)
	}
	return a, nil
}
