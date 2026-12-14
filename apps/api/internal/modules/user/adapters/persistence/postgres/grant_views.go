package postgres

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
)

func (r *GrantRepository) UserPermissions(c context.Context, id domain.UserID) ([]ports.PermissionGrantView, error) {
	rows, err := r.q.ListUserPermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.GrantRepository.UserPermissions", err)
	}
	result := make([]ports.PermissionGrantView, 0, len(rows))
	for _, row := range rows {
		createdAt, updatedAt, timeErr := requiredTimes(
			"user.GrantRepository.UserPermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		grantedBy := row.GrantedBy
		result = append(
			result,
			ports.PermissionGrantView{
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

func (r *GrantRepository) UserRoles(c context.Context, id domain.UserID) ([]ports.RoleGrantView, error) {
	rows, err := r.q.ListUserRoles(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.GrantRepository.UserRoles", err)
	}
	result := make([]ports.RoleGrantView, 0, len(rows))
	for _, row := range rows {
		createdAt, timeErr := requiredTime(
			"user.GrantRepository.UserRoles",
			row.CreatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		result = append(
			result,
			ports.RoleGrantView{
				RoleID:     row.RoleID,
				RoleKey:    row.RoleKey,
				RoleName:   row.RoleName,
				AssignedBy: row.AssignedBy,
				CreatedAt:  createdAt,
			},
		)
	}
	return result, nil
}
