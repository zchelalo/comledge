package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

type PermissionGrantView struct {
	PermissionID  uuid.UUID
	PermissionKey string
	Effect        enums.PermissionEffect
	GrantedBy     *uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type RoleGrantView struct {
	RoleID     uuid.UUID
	RoleKey    string
	RoleName   string
	AssignedBy uuid.UUID
	CreatedAt  time.Time
}

type UserGrantReader interface {
	UserPermissions(ctx context.Context, userID domain.UserID) ([]PermissionGrantView, error)
	UserRoles(ctx context.Context, userID domain.UserID) ([]RoleGrantView, error)
}

type RoleGrantReader interface {
	RolePermissions(ctx context.Context, roleID domain.RoleID) ([]PermissionGrantView, error)
}

type GrantStore interface {
	AssignRole(ctx context.Context, grant domain.UserRole) (bool, error)
	RemoveRole(ctx context.Context, userID domain.UserID, roleID domain.RoleID) (bool, error)
	SetPermission(ctx context.Context, grant domain.UserPermission) (bool, error)
	RemovePermission(ctx context.Context, userID domain.UserID, permissionID domain.PermissionID) (bool, error)
	ListUserRoles(ctx context.Context, userID domain.UserID) ([]domain.UserRole, error)
	ListUserPermissions(ctx context.Context, userID domain.UserID) ([]domain.UserPermission, error)
}

type RolePermissionStore interface {
	SetRolePermission(ctx context.Context, grant domain.RolePermission) (bool, error)
	RemoveRolePermission(ctx context.Context, roleID domain.RoleID, permissionID domain.PermissionID) (bool, error)
	ListRolePermissions(ctx context.Context, roleID domain.RoleID) ([]domain.RolePermission, error)
}
