package postgres

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	"github.com/zchelalo/comledge/apps/api/internal/db/sqlc/auth"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type credentialQueries interface {
	CreateAccount(context.Context, authdb.CreateAccountParams) error
	GetAccountByEmail(context.Context, string) (authdb.User, error)
	GetAccountByEmailForUpdate(context.Context, string) (authdb.User, error)
	GetAccountByID(context.Context, uuid.UUID) (authdb.User, error)
	GetAccountByIDForUpdate(context.Context, uuid.UUID) (authdb.User, error)
	UpdateAccountPassword(context.Context, authdb.UpdateAccountPasswordParams) (int64, error)
}

type CredentialRepository struct{ q credentialQueries }

func NewCredentialRepository(db authdb.DBTX) *CredentialRepository {
	return &CredentialRepository{q: authdb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.CredentialStore = (*CredentialRepository)(nil)

var _ ports.LoginStore = (*CredentialRepository)(nil)

var _ ports.PasswordStore = (*CredentialRepository)(nil)

var _ ports.RefreshAccountStore = (*CredentialRepository)(nil)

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

func (r *CredentialRepository) ByEmailForUpdate(
	ctx context.Context,
	email domain.Email,
) (domain.Account, error) {
	v, err := r.q.GetAccountByEmailForUpdate(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, ports.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, pgerrors.Map("auth.CredentialRepository.ByEmailForUpdate", err)
	}
	a, err := accountFromRow(v)
	if err != nil {
		return domain.Account{}, apperror.ErrMapping.At("auth.CredentialRepository.ByEmailForUpdate").Because(err)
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

func (r *CredentialRepository) ByIDForUpdate(
	ctx context.Context,
	id domain.AccountID,
) (domain.Account, error) {
	v, err := r.q.GetAccountByIDForUpdate(ctx, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Account{}, ports.ErrAccountNotFound
	}
	if err != nil {
		return domain.Account{}, pgerrors.Map("auth.CredentialRepository.ByIDForUpdate", err)
	}
	a, err := accountFromRow(v)
	if err != nil {
		return domain.Account{}, apperror.ErrMapping.At("auth.CredentialRepository.ByIDForUpdate").Because(err)
	}
	return a, nil
}

func (r *CredentialRepository) UpdatePassword(
	ctx context.Context,
	id domain.AccountID,
	passwordHash string,
	now time.Time,
) error {
	affected, err := r.q.UpdateAccountPassword(
		ctx,
		authdb.UpdateAccountPasswordParams{
			ID:           id.UUID(),
			PasswordHash: passwordHash,
			UpdatedAt:    ts(now),
		},
	)
	if err != nil {
		return pgerrors.Map("auth.CredentialRepository.UpdatePassword", err)
	}
	if affected == 0 {
		return ports.ErrAccountNotFound
	}
	return nil
}
