package postgres

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

func (r *PermissionRepository) ListArticleUserPermissions(
	c context.Context,
	id domain.ArticleID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListArticleUserPermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListArticleUserPermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListArticleUserPermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:   row.UserID,
				PermissionID:  row.PermissionID,
				PermissionKey: row.PermissionKey,
				Effect:        row.Effect,
				GrantedBy:     &grantedBy,
				CreatedAt:     createdAt,
				UpdatedAt:     updatedAt,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) ListArticleRolePermissions(
	c context.Context,
	id domain.ArticleID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListArticleRolePermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListArticleRolePermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListArticleRolePermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:   row.RoleID,
				PermissionID:  row.PermissionID,
				PermissionKey: row.PermissionKey,
				Effect:        row.Effect,
				GrantedBy:     &grantedBy,
				CreatedAt:     createdAt,
				UpdatedAt:     updatedAt,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) SetUserPermission(c context.Context, g domain.UserPermission) (bool, error) {
	affected, e := r.q.SetArticleUserPermission(
		c,
		articledb.SetArticleUserPermissionParams{
			ArticleID:    g.ArticleID().UUID(),
			UserID:       g.UserID().UUID(),
			PermissionID: g.PermissionID().UUID(),
			Effect:       g.Effect(),
			GrantedBy:    g.GrantedBy().UUID(),
			CreatedAt:    ts(g.CreatedAt()),
			UpdatedAt:    ts(g.UpdatedAt()),
		},
	)
	if e != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetUserPermission", e)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) SetRolePermission(c context.Context, g domain.RolePermission) (bool, error) {
	affected, e := r.q.SetArticleRolePermission(
		c,
		articledb.SetArticleRolePermissionParams{
			ArticleID:    g.ArticleID().UUID(),
			RoleID:       g.RoleID().UUID(),
			PermissionID: g.PermissionID().UUID(),
			Effect:       g.Effect(),
			GrantedBy:    g.GrantedBy().UUID(),
			CreatedAt:    ts(g.CreatedAt()),
			UpdatedAt:    ts(g.UpdatedAt()),
		},
	)
	if e != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetRolePermission", e)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) RemoveUserPermission(
	c context.Context,
	a domain.ArticleID,
	u domain.UserID,
	p domain.PermissionID,
) (bool, error) {
	affected, e := r.q.RemoveArticleUserPermission(
		c,
		articledb.RemoveArticleUserPermissionParams{ArticleID: a.UUID(), UserID: u.UUID(), PermissionID: p.UUID()},
	)
	if e != nil {
		return false, pgerrors.Map("article.PermissionRepository.RemoveUserPermission", e)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) RemoveRolePermission(
	c context.Context,
	a domain.ArticleID,
	u domain.RoleID,
	p domain.PermissionID,
) (bool, error) {
	affected, e := r.q.RemoveArticleRolePermission(
		c,
		articledb.RemoveArticleRolePermissionParams{ArticleID: a.UUID(), RoleID: u.UUID(), PermissionID: p.UUID()},
	)
	if e != nil {
		return false, pgerrors.Map("article.PermissionRepository.RemoveRolePermission", e)
	}
	return affected > 0, nil
}
