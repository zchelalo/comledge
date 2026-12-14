package postgres

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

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
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListUserTypePermissions",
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
				PrincipalID:       row.UserID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				GrantedBy:         &grantedBy,
				CreatedAt:         createdAt,
				UpdatedAt:         updatedAt,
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
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListRoleTypePermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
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
				CreatedAt:         createdAt,
				UpdatedAt:         updatedAt,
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
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListUserLevelPermissions",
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
				PrincipalID:       row.UserID,
				PrincipalName:     row.PrincipalName,
				PrincipalDetail:   row.PrincipalDetail,
				PrincipalInactive: row.PrincipalInactive,
				PermissionID:      row.PermissionID,
				PermissionKey:     row.PermissionKey,
				Effect:            row.Effect,
				GrantedBy:         &grantedBy,
				CreatedAt:         createdAt,
				UpdatedAt:         updatedAt,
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
		createdAt, updatedAt, timeErr := aclTimes(
			"article.PermissionRepository.ListRoleLevelPermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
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
				CreatedAt:         createdAt,
				UpdatedAt:         updatedAt,
			},
		)
	}
	return result, nil
}
