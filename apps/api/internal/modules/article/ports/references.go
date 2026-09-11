package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type UserReferenceRepository interface {
	Lock(ctx context.Context, id domain.UserID) error
}

type RoleReferenceRepository interface {
	Lock(ctx context.Context, id domain.RoleID) error
}

type PermissionReferenceRepository interface {
	KeyByID(ctx context.Context, id domain.PermissionID) (string, error)
}
