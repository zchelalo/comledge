package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type UserReferenceRepository interface {
	Exists(ctx context.Context, id domain.UserID) (bool, error)
}

type RoleReferenceRepository interface {
	Exists(ctx context.Context, id domain.RoleID) (bool, error)
}

type PermissionReferenceRepository interface {
	Exists(ctx context.Context, id domain.PermissionID) (bool, error)
}
