package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type grantQueries interface {
	AssignUserRole(context.Context, userdb.AssignUserRoleParams) (int64, error)
	RemoveUserRole(context.Context, userdb.RemoveUserRoleParams) (int64, error)
	SetUserPermission(context.Context, userdb.SetUserPermissionParams) (int64, error)
	RemoveUserPermission(context.Context, userdb.RemoveUserPermissionParams) (int64, error)
	ListUserRoles(context.Context, uuid.UUID) ([]userdb.ListUserRolesRow, error)
	ListUserPermissions(context.Context, uuid.UUID) ([]userdb.ListUserPermissionsRow, error)
	ListRolePermissions(context.Context, uuid.UUID) ([]userdb.ListRolePermissionsRow, error)
	SetRolePermission(context.Context, userdb.SetRolePermissionParams) (int64, error)
	RemoveRolePermission(context.Context, userdb.RemoveRolePermissionParams) (int64, error)
	LockPermission(context.Context, uuid.UUID) (uuid.UUID, error)
	IsActiveDirectSuperadmin(context.Context, userdb.IsActiveDirectSuperadminParams) (bool, error)
	IsDirectSuperadmin(context.Context, userdb.IsDirectSuperadminParams) (bool, error)
	CountActiveDirectSuperadmins(context.Context, uuid.UUID) (int64, error)
	LoadGlobalAuthorization(context.Context, uuid.UUID) ([]userdb.LoadGlobalAuthorizationRow, error)
}

type GrantRepository struct{ q grantQueries }

func NewGrantRepository(db userdb.DBTX) *GrantRepository {
	return &GrantRepository{q: userdb.New(txpostgres.NewContextDBTX(db))}
}

func (r *GrantRepository) GlobalRules(ctx context.Context, userID domain.UserID) (ports.AuthorizationGrants, error) {
	rows, err := r.q.LoadGlobalAuthorization(ctx, userID.UUID())
	if err != nil {
		return ports.AuthorizationGrants{}, pgerrors.Map("user.GrantRepository.GlobalRules", err)
	}
	grants := ports.AuthorizationGrants{
		Direct:  make([]ports.AuthorizationRule, 0),
		RoleIDs: make([]domain.RoleID, 0),
		Roles:   make(map[domain.RoleID][]ports.AuthorizationRule),
	}
	seenRoles := make(map[domain.RoleID]struct{})
	for _, row := range rows {
		rule := ports.AuthorizationRule{Key: row.PermissionKey, Effect: row.Effect}
		if row.RoleID == nil {
			grants.Direct = append(grants.Direct, rule)
			continue
		}
		roleID, err := domain.NewRoleID(*row.RoleID)
		if err != nil {
			return ports.AuthorizationGrants{}, apperror.ErrMapping.At("user.GrantRepository.GlobalRules").Because(err)
		}
		if _, ok := seenRoles[roleID]; !ok {
			seenRoles[roleID] = struct{}{}
			grants.RoleIDs = append(grants.RoleIDs, roleID)
		}
		grants.Roles[roleID] = append(grants.Roles[roleID], rule)
	}
	return grants, nil
}

var _ ports.GrantStore = (*GrantRepository)(nil)

var _ ports.SuperadminStore = (*GrantRepository)(nil)

func (r *GrantRepository) LockPermission(c context.Context, id domain.PermissionID) error {
	_, err := r.q.LockPermission(c, id.UUID())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ports.ErrPermissionNotFound.
				At("user.GrantRepository.LockPermission").
				Because(err)
		}
		return pgerrors.Map("user.GrantRepository.LockPermission", err)
	}
	return nil
}

func (r *GrantRepository) IsActiveDirectSuperadmin(
	c context.Context,
	userID domain.UserID,
	permissionID domain.PermissionID,
) (bool, error) {
	active, err := r.q.IsActiveDirectSuperadmin(
		c,
		userdb.IsActiveDirectSuperadminParams{UserID: userID.UUID(), PermissionID: permissionID.UUID()},
	)
	if err != nil {
		return false, pgerrors.Map("user.GrantRepository.IsActiveDirectSuperadmin", err)
	}
	return active, nil
}

func (r *GrantRepository) IsDirectSuperadmin(
	c context.Context,
	userID domain.UserID,
	permissionID domain.PermissionID,
) (bool, error) {
	active, err := r.q.IsDirectSuperadmin(
		c,
		userdb.IsDirectSuperadminParams{UserID: userID.UUID(), PermissionID: permissionID.UUID()},
	)
	if err != nil {
		return false, pgerrors.Map("user.GrantRepository.IsDirectSuperadmin", err)
	}
	return active, nil
}

func (r *GrantRepository) CountActiveDirectSuperadmins(
	c context.Context,
	permissionID domain.PermissionID,
) (int64, error) {
	count, err := r.q.CountActiveDirectSuperadmins(c, permissionID.UUID())
	if err != nil {
		return 0, pgerrors.Map("user.GrantRepository.CountActiveDirectSuperadmins", err)
	}
	return count, nil
}

func (r *GrantRepository) AssignRole(c context.Context, g domain.UserRole) (bool, error) {
	affected, e := r.q.AssignUserRole(
		c,
		userdb.AssignUserRoleParams{
			UserID:     g.UserID().UUID(),
			RoleID:     g.RoleID().UUID(),
			AssignedBy: g.AssignedBy().UUID(),
			CreatedAt:  ts(g.CreatedAt()),
		},
	)
	if e != nil {
		return false, pgerrors.Map("user.GrantRepository.AssignRole", e)
	}
	return affected > 0, nil
}

func (r *GrantRepository) RemoveRole(c context.Context, u domain.UserID, role domain.RoleID) (bool, error) {
	affected, e := r.q.RemoveUserRole(c, userdb.RemoveUserRoleParams{UserID: u.UUID(), RoleID: role.UUID()})
	if e != nil {
		return false, pgerrors.Map("user.GrantRepository.RemoveRole", e)
	}
	return affected > 0, nil
}

func (r *GrantRepository) SetPermission(c context.Context, g domain.UserPermission) (bool, error) {
	affected, e := r.q.SetUserPermission(
		c,
		userdb.SetUserPermissionParams{
			UserID:       g.UserID().UUID(),
			PermissionID: g.PermissionID().UUID(),
			Effect:       g.Effect(),
			GrantedBy:    g.GrantedBy().UUID(),
			CreatedAt:    ts(g.CreatedAt()),
			UpdatedAt:    ts(g.UpdatedAt()),
		},
	)
	if e != nil {
		return false, pgerrors.Map("user.GrantRepository.SetPermission", e)
	}
	return affected > 0, nil
}

func (r *GrantRepository) RemovePermission(c context.Context, u domain.UserID, p domain.PermissionID) (bool, error) {
	affected, e := r.q.RemoveUserPermission(
		c,
		userdb.RemoveUserPermissionParams{UserID: u.UUID(), PermissionID: p.UUID()},
	)
	if e != nil {
		return false, pgerrors.Map("user.GrantRepository.RemovePermission", e)
	}
	return affected > 0, nil
}

func (r *GrantRepository) ListUserRoles(c context.Context, id domain.UserID) ([]domain.UserRole, error) {
	rows, err := r.q.ListUserRoles(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.GrantRepository.ListUserRoles", err)
	}
	result := make([]domain.UserRole, 0, len(rows))
	for _, row := range rows {
		userID, err := domain.NewUserID(row.UserID)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserRoles").Because(err)
		}
		roleID, err := domain.NewRoleID(row.RoleID)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserRoles").Because(err)
		}
		assignedBy, err := domain.NewUserID(row.AssignedBy)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserRoles").Because(err)
		}
		createdAt, timeErr := requiredTime(
			"user.GrantRepository.ListUserRoles",
			row.CreatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		result = append(result, domain.NewUserRole(userID, roleID, assignedBy, createdAt))
	}
	return result, nil
}

func (r *GrantRepository) ListUserPermissions(c context.Context, id domain.UserID) ([]domain.UserPermission, error) {
	rows, err := r.q.ListUserPermissions(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("user.GrantRepository.ListUserPermissions", err)
	}
	result := make([]domain.UserPermission, 0, len(rows))
	for _, row := range rows {
		userID, err := domain.NewUserID(row.UserID)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserPermissions").Because(err)
		}
		permissionID, err := domain.NewPermissionID(row.PermissionID)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserPermissions").Because(err)
		}
		grantedBy, err := domain.NewUserID(row.GrantedBy)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserPermissions").Because(err)
		}
		createdAt, updatedAt, timeErr := requiredTimes(
			"user.GrantRepository.ListUserPermissions",
			row.CreatedAt,
			row.UpdatedAt,
		)
		if timeErr != nil {
			return nil, timeErr
		}
		value, err := domain.RehydrateUserPermission(
			userID,
			permissionID,
			row.Effect,
			grantedBy,
			createdAt,
			updatedAt,
		)
		if err != nil {
			return nil, apperror.ErrMapping.At("user.GrantRepository.ListUserPermissions").Because(err)
		}
		result = append(result, value)
	}
	return result, nil
}

var _ ports.RolePermissionStore = (*RolePermissionRepository)(nil)

var _ ports.UserGrantReader = (*GrantRepository)(nil)

var _ ports.RoleGrantReader = (*RolePermissionRepository)(nil)
