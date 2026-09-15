package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type PermissionStore interface {
	ByID(ctx context.Context, id domain.PermissionID) (domain.Permission, error)
	ByKey(ctx context.Context, key domain.Key) (domain.Permission, error)
	List(ctx context.Context, search, cursor string, limit int32) ([]domain.Permission, string, string, error)
}
