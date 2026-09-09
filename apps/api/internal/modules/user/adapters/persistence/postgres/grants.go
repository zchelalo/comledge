package postgres

import (
	"context"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"uuid"
)

type grantQueries interface {
	AssignUserRole(context.Context, userdb.AssignUserRoleParams) error
	RemoveUserRole(context.Context, userdb.RemoveUserRoleParams) (int64, error)
	SetUserPermission(context.Context, userdb.SetUserPermissionParams) error
	RemoveUserPermission(context.Context, userdb.RemoveUserPermissionParams) (int64, error)
}
type GrantRepository struct{ q grantQueries }

func NewGrantRepository(db userdb.DBTX) *GrantRepository { return &GrantRepository{q: userdb.New(db)} }

var _ ports.GrantStore = (*GrantRepository)(nil)

func (r *GrantRepository) AssignRole(c context.Context, g domain.UserRole) error {
	e := r.q.AssignUserRole(c, userdb.AssignUserRoleParams{UserID: g.UserID().UUID(), RoleID: g.RoleID().UUID(), AssignedBy: g.AssignedBy().UUID(), CreatedAt: ts(g.CreatedAt())})
	if e != nil {
		return pgerrors.Map("user.GrantRepository.AssignRole", e)
	}
	return nil
}
func (r *GrantRepository) RemoveRole(c context.Context, u domain.UserID, role domain.RoleID) error {
	_, e := r.q.RemoveUserRole(c, userdb.RemoveUserRoleParams{UserID: u.UUID(), RoleID: role.UUID()})
	if e != nil {
		return pgerrors.Map("user.GrantRepository.RemoveRole", e)
	}
	return nil
}
func (r *GrantRepository) SetPermission(c context.Context, g domain.UserPermission) error {
	e := r.q.SetUserPermission(c, userdb.SetUserPermissionParams{UserID: g.UserID().UUID(), PermissionID: g.PermissionID().UUID(), Effect: g.Effect(), GrantedBy: g.GrantedBy().UUID(), CreatedAt: ts(g.CreatedAt()), UpdatedAt: ts(g.UpdatedAt())})
	if e != nil {
		return pgerrors.Map("user.GrantRepository.SetPermission", e)
	}
	return nil
}
func (r *GrantRepository) RemovePermission(c context.Context, u domain.UserID, p domain.PermissionID) error {
	_, e := r.q.RemoveUserPermission(c, userdb.RemoveUserPermissionParams{UserID: u.UUID(), PermissionID: p.UUID()})
	if e != nil {
		return pgerrors.Map("user.GrantRepository.RemovePermission", e)
	}
	return nil
}

type UserReferenceRepository struct {
	q interface {
		UserExists(context.Context, uuid.UUID) (bool, error)
	}
}

func NewUserReferenceRepository(db userdb.DBTX) *UserReferenceRepository {
	return &UserReferenceRepository{q: userdb.New(db)}
}

var _ ports.UserReferenceRepository = (*UserReferenceRepository)(nil)

func (r *UserReferenceRepository) Exists(c context.Context, id domain.UserID) (bool, error) {
	v, e := r.q.UserExists(c, id.UUID())
	if e != nil {
		return false, pgerrors.Map("user.UserReferenceRepository.Exists", e)
	}
	return v, nil
}
