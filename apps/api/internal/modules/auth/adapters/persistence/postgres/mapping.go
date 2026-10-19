package postgres

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/sqlc/auth"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
func nullableTS(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return ts(*t)
}

func readTS(v pgtype.Timestamptz) (time.Time, error) {
	if !v.Valid {
		return time.Time{}, apperror.ErrMapping
	}
	return v.Time, nil
}

func readNullableTS(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func accountFromRow(r authdb.User) (domain.Account, error) {
	id, err := domain.NewAccountID(r.ID)
	if err != nil {
		return domain.Account{}, err
	}
	email, err := domain.NewEmail(r.Email)
	if err != nil {
		return domain.Account{}, err
	}
	hash, err := domain.NewPasswordHash(r.PasswordHash)
	if err != nil {
		return domain.Account{}, err
	}
	created, err := readTS(r.CreatedAt)
	if err != nil {
		return domain.Account{}, err
	}
	updated, err := readTS(r.UpdatedAt)
	if err != nil {
		return domain.Account{}, err
	}
	return domain.RehydrateAccount(
		id,
		email,
		hash,
		r.CredentialVersion,
		created,
		updated,
		readNullableTS(r.DeletedAt),
	), nil
}

func tokenFromRow(r authdb.RefreshToken) (domain.RefreshToken, error) {
	id, err := domain.NewRefreshTokenID(r.ID)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	accountID, err := domain.NewAccountID(r.UserID)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	hash, err := domain.NewTokenHash(r.TokenHash)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	expires, err := readTS(r.ExpiresAt)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	created, err := readTS(r.CreatedAt)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	return domain.RehydrateRefreshToken(id, accountID, hash, expires, readNullableTS(r.RevokedAt), created), nil
}
