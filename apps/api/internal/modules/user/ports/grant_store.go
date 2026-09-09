package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

type GrantStore interface {
	AssignRole(ctx context.Context, grant domain.UserRole) error
	RemoveRole(ctx context.Context, userID domain.UserID, roleID domain.RoleID) error
	SetPermission(ctx context.Context, grant domain.UserPermission) error
	RemovePermission(ctx context.Context, userID domain.UserID, permissionID domain.PermissionID) error
}

type UserReferenceRepository interface {
	Exists(ctx context.Context, id domain.UserID) (bool, error)
}
