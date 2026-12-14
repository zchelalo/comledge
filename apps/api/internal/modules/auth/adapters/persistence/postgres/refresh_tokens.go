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

type refreshTokenQueries interface {
	CreateRefreshToken(context.Context, authdb.CreateRefreshTokenParams) error
	GetRefreshTokenByHash(context.Context, string) (authdb.RefreshToken, error)
	GetRefreshTokenByHashForUpdate(context.Context, string) (authdb.RefreshToken, error)
	RevokeRefreshTokensForUser(context.Context, authdb.RevokeRefreshTokensForUserParams) error
	UpdateRefreshToken(context.Context, authdb.UpdateRefreshTokenParams) (int64, error)
}

type RefreshTokenRepository struct{ q refreshTokenQueries }

func NewRefreshTokenRepository(db authdb.DBTX) *RefreshTokenRepository {
	return &RefreshTokenRepository{q: authdb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.RefreshTokenStore = (*RefreshTokenRepository)(nil)

func (r *RefreshTokenRepository) Create(ctx context.Context, t domain.RefreshToken) error {
	err := r.q.CreateRefreshToken(
		ctx,
		authdb.CreateRefreshTokenParams{
			ID:        t.ID().UUID(),
			UserID:    t.AccountID().UUID(),
			TokenHash: t.TokenHash().String(),
			ExpiresAt: ts(t.ExpiresAt()),
			RevokedAt: nullableTS(t.RevokedAt()),
			CreatedAt: ts(t.CreatedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("auth.RefreshTokenRepository.Create", err)
	}
	return nil
}

func (r *RefreshTokenRepository) ByHash(ctx context.Context, h domain.TokenHash) (domain.RefreshToken, error) {
	v, err := r.q.GetRefreshTokenByHash(ctx, h.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, ports.ErrRefreshTokenNotFound
	}
	if err != nil {
		return domain.RefreshToken{}, pgerrors.Map("auth.RefreshTokenRepository.ByHash", err)
	}
	t, err := tokenFromRow(v)
	if err != nil {
		return domain.RefreshToken{}, apperror.ErrMapping.At("auth.RefreshTokenRepository.ByHash").Because(err)
	}
	return t, nil
}

func (r *RefreshTokenRepository) ByHashForUpdate(ctx context.Context, h domain.TokenHash) (domain.RefreshToken, error) {
	v, err := r.q.GetRefreshTokenByHashForUpdate(ctx, h.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RefreshToken{}, ports.ErrRefreshTokenNotFound
	}
	if err != nil {
		return domain.RefreshToken{}, pgerrors.Map("auth.RefreshTokenRepository.ByHashForUpdate", err)
	}
	t, err := tokenFromRow(v)
	if err != nil {
		return domain.RefreshToken{}, apperror.ErrMapping.At("auth.RefreshTokenRepository.ByHashForUpdate").Because(err)
	}
	return t, nil
}

func (r *RefreshTokenRepository) Update(ctx context.Context, t domain.RefreshToken) error {
	affected, err := r.q.UpdateRefreshToken(
		ctx,
		authdb.UpdateRefreshTokenParams{
			ID:        t.ID().UUID(),
			ExpiresAt: ts(t.ExpiresAt()),
			RevokedAt: nullableTS(t.RevokedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("auth.RefreshTokenRepository.Update", err)
	}
	if affected == 0 {
		return ports.ErrRefreshTokenNotFound
	}
	return nil
}

func (r *RefreshTokenRepository) RevokeAllForUser(
	ctx context.Context,
	userID uuid.UUID,
	now time.Time,
) error {
	err := r.q.RevokeRefreshTokensForUser(
		ctx,
		authdb.RevokeRefreshTokensForUserParams{
			UserID:    userID,
			RevokedAt: ts(now),
		},
	)
	if err != nil {
		return pgerrors.Map("auth.RefreshTokenRepository.RevokeAllForUser", err)
	}
	return nil
}
