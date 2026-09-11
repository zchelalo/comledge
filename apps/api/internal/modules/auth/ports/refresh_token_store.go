package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
)

type RefreshTokenStore interface {
	Create(ctx context.Context, token domain.RefreshToken) error
	ByHash(ctx context.Context, hash domain.TokenHash) (domain.RefreshToken, error)
	ByHashForUpdate(ctx context.Context, hash domain.TokenHash) (domain.RefreshToken, error)
	Update(ctx context.Context, token domain.RefreshToken) error
}
