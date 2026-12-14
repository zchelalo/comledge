package postgres

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type RolePermissionRepository struct{ q grantQueries }

func NewRolePermissionRepository(db userdb.DBTX) *RolePermissionRepository {
	return &RolePermissionRepository{q: userdb.New(txpostgres.NewContextDBTX(db))}
}

func (r *RolePermissionRepository) SetRolePermission(c context.Context, grant domain.RolePermission) (bool, error) {
	affected, err := r.q.SetRolePermission(
		c,
		userdb.SetRolePermissionParams{
			RoleID:       grant.RoleID().UUID(),
			PermissionID: grant.PermissionID().UUID(),
			Effect:       grant.Effect(),
			CreatedAt:    ts(grant.CreatedAt()),
			UpdatedAt:    ts(grant.UpdatedAt()),
		},
	)
	if err != nil {
		return false, pgerrors.Map("user.RolePermissionRepository.Set", err)
	}
	return affected > 0, nil
}

func (r *RolePermissionRepository) RemoveRolePermission(
	c context.Context,
	roleID domain.RoleID,
	permissionID domain.PermissionID,
) (bool, error) {
	affected, err := r.q.RemoveRolePermission(
		c,
		userdb.RemoveRolePermissionParams{RoleID: roleID.UUID(), PermissionID: permissionID.UUID()},
	)
	if err != nil {
		return false, pgerrors.Map("user.RolePermissionRepository.Remove", err)
	}
	return affected > 0, nil
}

func (r *RolePermissionRepository) ListRolePermissions(
	c context.Context,
	roleID domain.RoleID,
) ([]domain.RolePermission, error) {
	rows, err := r.q.ListRolePermissions(c, roleID.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.RolePermissionRepository.List", err)
	}
	result := make([]domain.RolePermission, 0, len(rows))
	for _, row := range rows {
		permissionID, err := domain.NewPermissionID(row.PermissionID)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.RolePermissionRepository.List").Because(err)
		}
		createdAt, updatedAt, timeErr := requiredTimes(
			"user.RolePermissionRepository.List",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		value, err := domain.RehydrateRolePermission(
			roleID,
			permissionID,
			row.Effect,
			createdAt,
			updatedAt,
		)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.RolePermissionRepository.List").Because(err)
		}
		result = append(result, value)
	}
	return result, nil
}

func (r *RolePermissionRepository) RolePermissions(
	c context.Context,
	id domain.RoleID,
) ([]ports.PermissionGrantView, error) {
	rows, err := r.q.ListRolePermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.RolePermissionRepository.RolePermissions", err)
	}
	result := make([]ports.PermissionGrantView, 0, len(rows))
	for _, row := range rows {
		createdAt, updatedAt, timeErr := requiredTimes(
			"user.RolePermissionRepository.RolePermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		result = append(
			result,
			ports.PermissionGrantView{
				PermissionID:  row.PermissionID,
				PermissionKey: row.PermissionKey,
				Effect:        row.Effect,
				CreatedAt:     createdAt,
				UpdatedAt:     updatedAt,
			},
		)
	}
	return result, nil
}
