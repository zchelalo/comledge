package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type PermissionStore interface {
	SetUserPermission(ctx context.Context, grant domain.UserPermission) error
	SetRolePermission(ctx context.Context, grant domain.RolePermission) error
	RemoveUserPermission(ctx context.Context, articleID domain.ArticleID, userID domain.UserID, permissionID domain.PermissionID) error
	RemoveRolePermission(ctx context.Context, articleID domain.ArticleID, roleID domain.RoleID, permissionID domain.PermissionID) error
}
