package postgres

import (
	"context"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type permissionQueries interface {
	SetArticleUserPermission(context.Context, articledb.SetArticleUserPermissionParams) error
	SetArticleRolePermission(context.Context, articledb.SetArticleRolePermissionParams) error
	RemoveArticleUserPermission(context.Context, articledb.RemoveArticleUserPermissionParams) (int64, error)
	RemoveArticleRolePermission(context.Context, articledb.RemoveArticleRolePermissionParams) (int64, error)
}
type PermissionRepository struct{ q permissionQueries }

func NewPermissionRepository(db articledb.DBTX) *PermissionRepository {
	return &PermissionRepository{q: articledb.New(db)}
}

var _ ports.PermissionStore = (*PermissionRepository)(nil)

func (r *PermissionRepository) SetUserPermission(c context.Context, g domain.UserPermission) error {
	e := r.q.SetArticleUserPermission(c, articledb.SetArticleUserPermissionParams{ArticleID: g.ArticleID().UUID(), UserID: g.UserID().UUID(), PermissionID: g.PermissionID().UUID(), Effect: g.Effect(), GrantedBy: g.GrantedBy().UUID(), CreatedAt: ts(g.CreatedAt()), UpdatedAt: ts(g.UpdatedAt())})
	if e != nil {
		return pgerrors.Map("article.PermissionRepository.SetUserPermission", e)
	}
	return nil
}
func (r *PermissionRepository) SetRolePermission(c context.Context, g domain.RolePermission) error {
	e := r.q.SetArticleRolePermission(c, articledb.SetArticleRolePermissionParams{ArticleID: g.ArticleID().UUID(), RoleID: g.RoleID().UUID(), PermissionID: g.PermissionID().UUID(), Effect: g.Effect(), GrantedBy: g.GrantedBy().UUID(), CreatedAt: ts(g.CreatedAt()), UpdatedAt: ts(g.UpdatedAt())})
	if e != nil {
		return pgerrors.Map("article.PermissionRepository.SetRolePermission", e)
	}
	return nil
}
func (r *PermissionRepository) RemoveUserPermission(c context.Context, a domain.ArticleID, u domain.UserID, p domain.PermissionID) error {
	_, e := r.q.RemoveArticleUserPermission(c, articledb.RemoveArticleUserPermissionParams{ArticleID: a.UUID(), UserID: u.UUID(), PermissionID: p.UUID()})
	if e != nil {
		return pgerrors.Map("article.PermissionRepository.RemoveUserPermission", e)
	}
	return nil
}
func (r *PermissionRepository) RemoveRolePermission(c context.Context, a domain.ArticleID, u domain.RoleID, p domain.PermissionID) error {
	_, e := r.q.RemoveArticleRolePermission(c, articledb.RemoveArticleRolePermissionParams{ArticleID: a.UUID(), RoleID: u.UUID(), PermissionID: p.UUID()})
	if e != nil {
		return pgerrors.Map("article.PermissionRepository.RemoveRolePermission", e)
	}
	return nil
}
