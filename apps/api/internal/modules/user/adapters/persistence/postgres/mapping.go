package postgres

import (
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
func nts(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return ts(*t)
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func optionalText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return text(s)
}
func searchText(s string) pgtype.Text {
	s = strings.TrimSpace(s)
	if s == "" {
		return pgtype.Text{}
	}
	return text(s)
}

func optText(s pgtype.Text) string {
	if !s.Valid {
		return ""
	}
	return s.String
}

func timeOf(v pgtype.Timestamptz) (time.Time, error) {
	if !v.Valid {
		return time.Time{}, apperror.ErrMapping
	}
	return v.Time, nil
}

func requiredTime(op string, value pgtype.Timestamptz) (time.Time, error) {
	parsed, err := timeOf(value)
	if err != nil {
		return time.Time{}, apperror.ErrMapping.At(op).Because(err)
	}
	return parsed, nil
}

func requiredTimes(
	op string,
	created pgtype.Timestamptz,
	updated pgtype.Timestamptz,
) (time.Time, time.Time, error) {
	createdAt, err := requiredTime(op, created)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	updatedAt, err := requiredTime(op, updated)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return createdAt, updatedAt, nil
}

func optTime(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func userFrom(r userdb.GetUserByIDRow) (domain.User, error) {
	id, e := domain.NewUserID(r.ID)
	if e != nil {
		return domain.User{}, e
	}
	mail, e := domain.NewEmail(r.Email)
	if e != nil {
		return domain.User{}, e
	}
	name, e := domain.NewPersonName(
		optText(r.FirstName),
		optText(r.SecondName),
		optText(r.FirstLastName),
		optText(r.SecondLastName),
	)
	if e != nil {
		return domain.User{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.User{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.User{}, e
	}
	return domain.RehydrateUserProfile(id, mail, name, c, u, optTime(r.DeletedAt)), nil
}

func roleFrom(r userdb.Role) (domain.Role, error) {
	id, e := domain.NewRoleID(r.ID)
	if e != nil {
		return domain.Role{}, e
	}
	k, e := domain.NewKey(r.Key)
	if e != nil {
		return domain.Role{}, e
	}
	n, e := domain.NewName(r.Name)
	if e != nil {
		return domain.Role{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.Role{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.Role{}, e
	}
	return domain.RehydrateRole(id, k, n, optText(r.Description), c, u, optTime(r.DeletedAt)), nil
}

func permissionFrom(r userdb.Permission) (domain.Permission, error) {
	id, e := domain.NewPermissionID(r.ID)
	if e != nil {
		return domain.Permission{}, e
	}
	k, e := domain.NewKey(r.Key)
	if e != nil {
		return domain.Permission{}, e
	}
	c, e := timeOf(r.CreatedAt)
	if e != nil {
		return domain.Permission{}, e
	}
	u, e := timeOf(r.UpdatedAt)
	if e != nil {
		return domain.Permission{}, e
	}
	return domain.RehydratePermission(id, k, r.Description, c, u), nil
}

func userRoleFrom(r userdb.UserRole) (domain.UserRole, error) {
	userID, err := domain.NewUserID(r.UserID)
	if err != nil {
		return domain.UserRole{}, err
	}
	roleID, err := domain.NewRoleID(r.RoleID)
	if err != nil {
		return domain.UserRole{}, err
	}
	assignedBy, err := domain.NewUserID(r.AssignedBy)
	if err != nil {
		return domain.UserRole{}, err
	}
	createdAt, err := timeOf(r.CreatedAt)
	if err != nil {
		return domain.UserRole{}, err
	}
	return domain.NewUserRole(userID, roleID, assignedBy, createdAt), nil
}

func userPermissionFrom(r userdb.UserPermission) (domain.UserPermission, error) {
	userID, err := domain.NewUserID(r.UserID)
	if err != nil {
		return domain.UserPermission{}, err
	}
	permissionID, err := domain.NewPermissionID(r.PermissionID)
	if err != nil {
		return domain.UserPermission{}, err
	}
	grantedBy, err := domain.NewUserID(r.GrantedBy)
	if err != nil {
		return domain.UserPermission{}, err
	}
	createdAt, err := timeOf(r.CreatedAt)
	if err != nil {
		return domain.UserPermission{}, err
	}
	updatedAt, err := timeOf(r.UpdatedAt)
	if err != nil {
		return domain.UserPermission{}, err
	}
	return domain.RehydrateUserPermission(userID, permissionID, r.Effect, grantedBy, createdAt, updatedAt)
}

func rolePermissionFrom(r userdb.RolePermission) (domain.RolePermission, error) {
	roleID, err := domain.NewRoleID(r.RoleID)
	if err != nil {
		return domain.RolePermission{}, err
	}
	permissionID, err := domain.NewPermissionID(r.PermissionID)
	if err != nil {
		return domain.RolePermission{}, err
	}
	createdAt, err := timeOf(r.CreatedAt)
	if err != nil {
		return domain.RolePermission{}, err
	}
	updatedAt, err := timeOf(r.UpdatedAt)
	if err != nil {
		return domain.RolePermission{}, err
	}
	return domain.RehydrateRolePermission(roleID, permissionID, r.Effect, createdAt, updatedAt)
}
