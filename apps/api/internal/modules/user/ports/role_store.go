package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type RoleStore interface {
	Create(ctx context.Context, role domain.Role) error
	ByID(ctx context.Context, id domain.RoleID) (domain.Role, error)
	ByKey(ctx context.Context, key domain.Key) (domain.Role, error)
	ByIDForUpdate(ctx context.Context, id domain.RoleID) (domain.Role, error)
	List(ctx context.Context, search, cursor string, limit int32) ([]domain.Role, string, string, error)
	Update(ctx context.Context, role domain.Role) error
}
