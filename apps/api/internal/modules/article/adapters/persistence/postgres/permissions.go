package postgres

import (
	"context"
	"uuid"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
)

type permissionQueries interface {
	SetArticleUserPermission(context.Context, articledb.SetArticleUserPermissionParams) (int64, error)
	SetArticleRolePermission(context.Context, articledb.SetArticleRolePermissionParams) (int64, error)
	RemoveArticleUserPermission(context.Context, articledb.RemoveArticleUserPermissionParams) (int64, error)
	RemoveArticleRolePermission(context.Context, articledb.RemoveArticleRolePermissionParams) (int64, error)
	SetUserArticleTypePermission(context.Context, articledb.SetUserArticleTypePermissionParams) (int64, error)
	SetRoleArticleTypePermission(context.Context, articledb.SetRoleArticleTypePermissionParams) (int64, error)
	SetUserArticleLevelPermission(context.Context, articledb.SetUserArticleLevelPermissionParams) (int64, error)
	SetRoleArticleLevelPermission(context.Context, articledb.SetRoleArticleLevelPermissionParams) (int64, error)
	RemoveUserArticleTypePermission(context.Context, articledb.RemoveUserArticleTypePermissionParams) (int64, error)
	RemoveRoleArticleTypePermission(context.Context, articledb.RemoveRoleArticleTypePermissionParams) (int64, error)
	RemoveUserArticleLevelPermission(context.Context, articledb.RemoveUserArticleLevelPermissionParams) (int64, error)
	RemoveRoleArticleLevelPermission(context.Context, articledb.RemoveRoleArticleLevelPermissionParams) (int64, error)
	ListArticleUserPermissions(context.Context, uuid.UUID) ([]articledb.ListArticleUserPermissionsRow, error)
	ListArticleRolePermissions(context.Context, uuid.UUID) ([]articledb.ListArticleRolePermissionsRow, error)
	ListUserArticleTypePermissions(context.Context, uuid.UUID) ([]articledb.ListUserArticleTypePermissionsRow, error)
	ListRoleArticleTypePermissions(context.Context, uuid.UUID) ([]articledb.ListRoleArticleTypePermissionsRow, error)
	ListUserArticleLevelPermissions(context.Context, uuid.UUID) ([]articledb.ListUserArticleLevelPermissionsRow, error)
	ListRoleArticleLevelPermissions(context.Context, uuid.UUID) ([]articledb.ListRoleArticleLevelPermissionsRow, error)
}

type PermissionRepository struct{ q permissionQueries }

func NewPermissionRepository(db articledb.DBTX) *PermissionRepository {
	return &PermissionRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.PermissionStore = (*PermissionRepository)(nil)

var _ ports.ScopedPermissionStore = (*PermissionRepository)(nil)
