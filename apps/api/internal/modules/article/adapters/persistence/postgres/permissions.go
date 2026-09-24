package postgres

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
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
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:   row.UserID,
				PermissionID:  row.PermissionID,
				PermissionKey: row.PermissionKey,
				Effect:        row.Effect,
				GrantedBy:     &grantedBy,
				CreatedAt:     row.CreatedAt.Time,
				UpdatedAt:     row.UpdatedAt.Time,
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
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:   row.RoleID,
				PermissionID:  row.PermissionID,
				PermissionKey: row.PermissionKey,
				Effect:        row.Effect,
				GrantedBy:     &grantedBy,
				CreatedAt:     row.CreatedAt.Time,
				UpdatedAt:     row.UpdatedAt.Time,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) ListUserTypePermissions(
	c context.Context,
	id domain.ArticleTypeID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListUserArticleTypePermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListUserTypePermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:       row.UserID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				GrantedBy:         &grantedBy,
				CreatedAt:         row.CreatedAt.Time,
				UpdatedAt:         row.UpdatedAt.Time,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) ListRoleTypePermissions(
	c context.Context,
	id domain.ArticleTypeID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListRoleArticleTypePermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListRoleTypePermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:       row.RoleID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				CreatedAt:         row.CreatedAt.Time,
				UpdatedAt:         row.UpdatedAt.Time,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) ListUserLevelPermissions(
	c context.Context,
	id domain.ArticleLevelID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListUserArticleLevelPermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListUserLevelPermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:       row.UserID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				GrantedBy:         &grantedBy,
				CreatedAt:         row.CreatedAt.Time,
				UpdatedAt:         row.UpdatedAt.Time,
			},
		)
	}
	return result, nil
}

func (r *PermissionRepository) ListRoleLevelPermissions(
	c context.Context,
	id domain.ArticleLevelID,
) ([]ports.ACLGrant, error) {
	rows, err := r.q.ListRoleArticleLevelPermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.PermissionRepository.ListRoleLevelPermissions", err)
	}
	result := make([]ports.ACLGrant, 0, len(rows))
	for _, row := range rows {
		result = append(
			result,
			ports.ACLGrant{
				PrincipalID:       row.RoleID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				CreatedAt:         row.CreatedAt.Time,
				UpdatedAt:         row.UpdatedAt.Time,
			},
		)
	}
	return result, nil
}

type PermissionRepository struct{ q permissionQueries }

func NewPermissionRepository(db articledb.DBTX) *PermissionRepository {
	return &PermissionRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.PermissionStore = (*PermissionRepository)(nil)

var _ ports.ScopedPermissionStore = (*PermissionRepository)(nil)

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

func (r *PermissionRepository) SetUserTypePermission(c context.Context, g domain.ScopedPermission) (bool, error) {
	affected, err := r.q.SetUserArticleTypePermission(
		c,
		articledb.SetUserArticleTypePermissionParams{
			UserID:        (*g.UserID()).UUID(),
			ArticleTypeID: (*g.TypeID()).UUID(),
			PermissionID:  g.PermissionID().UUID(),
			Effect:        g.Effect(),
			GrantedBy:     g.GrantedBy().UUID(),
			CreatedAt:     ts(g.CreatedAt()),
			UpdatedAt:     ts(g.UpdatedAt()),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetUserTypePermission", err)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) SetRoleTypePermission(c context.Context, g domain.ScopedPermission) (bool, error) {
	affected, err := r.q.SetRoleArticleTypePermission(
		c,
		articledb.SetRoleArticleTypePermissionParams{
			RoleID:        (*g.RoleID()).UUID(),
			ArticleTypeID: (*g.TypeID()).UUID(),
			PermissionID:  g.PermissionID().UUID(),
			Effect:        g.Effect(),
			CreatedAt:     ts(g.CreatedAt()),
			UpdatedAt:     ts(g.UpdatedAt()),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetRoleTypePermission", err)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) SetUserLevelPermission(c context.Context, g domain.ScopedPermission) (bool, error) {
	affected, err := r.q.SetUserArticleLevelPermission(
		c,
		articledb.SetUserArticleLevelPermissionParams{
			UserID:         (*g.UserID()).UUID(),
			ArticleLevelID: (*g.LevelID()).UUID(),
			PermissionID:   g.PermissionID().UUID(),
			Effect:         g.Effect(),
			GrantedBy:      g.GrantedBy().UUID(),
			CreatedAt:      ts(g.CreatedAt()),
			UpdatedAt:      ts(g.UpdatedAt()),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetUserLevelPermission", err)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) SetRoleLevelPermission(c context.Context, g domain.ScopedPermission) (bool, error) {
	affected, err := r.q.SetRoleArticleLevelPermission(
		c,
		articledb.SetRoleArticleLevelPermissionParams{
			RoleID:         (*g.RoleID()).UUID(),
			ArticleLevelID: (*g.LevelID()).UUID(),
			PermissionID:   g.PermissionID().UUID(),
			Effect:         g.Effect(),
			CreatedAt:      ts(g.CreatedAt()),
			UpdatedAt:      ts(g.UpdatedAt()),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.PermissionRepository.SetRoleLevelPermission", err)
	}
	return affected > 0, nil
}

func (r *PermissionRepository) RemoveUserTypePermission(
	c context.Context,
	t domain.ArticleTypeID,
	u domain.UserID,
	p domain.PermissionID,
) (bool, error) {
	return r.removeScoped(c, "RemoveUserArticleTypePermission", func() (int64, error) {
		return r.q.RemoveUserArticleTypePermission(
			c,
			articledb.RemoveUserArticleTypePermissionParams{
				UserID:        u.UUID(),
				ArticleTypeID: t.UUID(),
				PermissionID:  p.UUID(),
			},
		)
	})
}

func (r *PermissionRepository) RemoveRoleTypePermission(
	c context.Context,
	t domain.ArticleTypeID,
	role domain.RoleID,
	p domain.PermissionID,
) (bool, error) {
	return r.removeScoped(c, "RemoveRoleArticleTypePermission", func() (int64, error) {
		return r.q.RemoveRoleArticleTypePermission(
			c,
			articledb.RemoveRoleArticleTypePermissionParams{
				RoleID:        role.UUID(),
				ArticleTypeID: t.UUID(),
				PermissionID:  p.UUID(),
			},
		)
	})
}

func (r *PermissionRepository) RemoveUserLevelPermission(
	c context.Context,
	l domain.ArticleLevelID,
	u domain.UserID,
	p domain.PermissionID,
) (bool, error) {
	return r.removeScoped(c, "RemoveUserArticleLevelPermission", func() (int64, error) {
		return r.q.RemoveUserArticleLevelPermission(
			c,
			articledb.RemoveUserArticleLevelPermissionParams{
				UserID:         u.UUID(),
				ArticleLevelID: l.UUID(),
				PermissionID:   p.UUID(),
			},
		)
	})
}

func (r *PermissionRepository) RemoveRoleLevelPermission(
	c context.Context,
	l domain.ArticleLevelID,
	role domain.RoleID,
	p domain.PermissionID,
) (bool, error) {
	return r.removeScoped(c, "RemoveRoleArticleLevelPermission", func() (int64, error) {
		return r.q.RemoveRoleArticleLevelPermission(
			c,
			articledb.RemoveRoleArticleLevelPermissionParams{
				RoleID:         role.UUID(),
				ArticleLevelID: l.UUID(),
				PermissionID:   p.UUID(),
			},
		)
	})
}

func (r *PermissionRepository) removeScoped(
	c context.Context,
	operation string,
	remove func() (int64, error),
) (bool, error) {
	affected, err := remove()
	if err != nil {
		return false, pgerrors.Map("article.PermissionRepository."+operation, err)
	}
	return affected > 0, nil
}
