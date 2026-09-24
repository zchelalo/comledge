package ports

import (
	"context"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type ACLGrant struct {
	PrincipalID       uuid.UUID
	PrincipalName     string
	PrincipalDetail   string
	PrincipalInactive bool
	PermissionID      uuid.UUID
	PermissionKey     string
	Effect            enums.PermissionEffect
	GrantedBy         *uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type PermissionStore interface {
	SetUserPermission(ctx context.Context, grant domain.UserPermission) (bool, error)
	SetRolePermission(ctx context.Context, grant domain.RolePermission) (bool, error)
	RemoveUserPermission(
		ctx context.Context,
		articleID domain.ArticleID,
		userID domain.UserID,
		permissionID domain.PermissionID,
	) (bool, error)
	RemoveRolePermission(
		ctx context.Context,
		articleID domain.ArticleID,
		roleID domain.RoleID,
		permissionID domain.PermissionID,
	) (bool, error)
	ListArticleUserPermissions(ctx context.Context, articleID domain.ArticleID) ([]ACLGrant, error)
	ListArticleRolePermissions(ctx context.Context, articleID domain.ArticleID) ([]ACLGrant, error)
}

type ScopedPermissionStore interface {
	SetUserTypePermission(ctx context.Context, grant domain.ScopedPermission) (bool, error)
	SetRoleTypePermission(ctx context.Context, grant domain.ScopedPermission) (bool, error)
	SetUserLevelPermission(ctx context.Context, grant domain.ScopedPermission) (bool, error)
	SetRoleLevelPermission(ctx context.Context, grant domain.ScopedPermission) (bool, error)
	RemoveUserTypePermission(
		ctx context.Context,
		typeID domain.ArticleTypeID,
		userID domain.UserID,
		permissionID domain.PermissionID,
	) (bool, error)
	RemoveRoleTypePermission(
		ctx context.Context,
		typeID domain.ArticleTypeID,
		roleID domain.RoleID,
		permissionID domain.PermissionID,
	) (bool, error)
	RemoveUserLevelPermission(
		ctx context.Context,
		levelID domain.ArticleLevelID,
		userID domain.UserID,
		permissionID domain.PermissionID,
	) (bool, error)
	RemoveRoleLevelPermission(
		ctx context.Context,
		levelID domain.ArticleLevelID,
		roleID domain.RoleID,
		permissionID domain.PermissionID,
	) (bool, error)
	ListUserTypePermissions(ctx context.Context, typeID domain.ArticleTypeID) ([]ACLGrant, error)
	ListRoleTypePermissions(ctx context.Context, typeID domain.ArticleTypeID) ([]ACLGrant, error)
	ListUserLevelPermissions(ctx context.Context, levelID domain.ArticleLevelID) ([]ACLGrant, error)
	ListRoleLevelPermissions(ctx context.Context, levelID domain.ArticleLevelID) ([]ACLGrant, error)
}
