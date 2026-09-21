package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type SuperadminStore interface {
	LockPermission(ctx context.Context, permissionID domain.PermissionID) error
	IsActiveDirectSuperadmin(ctx context.Context, userID domain.UserID, permissionID domain.PermissionID) (bool, error)
	IsDirectSuperadmin(ctx context.Context, userID domain.UserID, permissionID domain.PermissionID) (bool, error)
	CountActiveDirectSuperadmins(ctx context.Context, permissionID domain.PermissionID) (int64, error)
}
