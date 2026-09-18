package domain

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type UserRole struct {
	userID     UserID
	roleID     RoleID
	assignedBy UserID
	createdAt  time.Time
}

func NewUserRole(userID UserID, roleID RoleID, assignedBy UserID, createdAt time.Time) UserRole {
	return UserRole{userID: userID, roleID: roleID, assignedBy: assignedBy, createdAt: createdAt}
}

func (grant UserRole) UserID() UserID       { return grant.userID }
func (grant UserRole) RoleID() RoleID       { return grant.roleID }
func (grant UserRole) AssignedBy() UserID   { return grant.assignedBy }
func (grant UserRole) CreatedAt() time.Time { return grant.createdAt }

type UserPermission struct {
	userID       UserID
	permissionID PermissionID
	effect       enums.PermissionEffect
	grantedBy    UserID
	createdAt    time.Time
	updatedAt    time.Time
}

type RolePermission struct {
	roleID       RoleID
	permissionID PermissionID
	effect       enums.PermissionEffect
	createdAt    time.Time
	updatedAt    time.Time
}

func NewRolePermission(
	roleID RoleID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	now time.Time,
) (RolePermission, error) {
	if !effect.Valid() {
		return RolePermission{}, ErrInvalidPermissionEffect
	}
	return RolePermission{
		roleID:       roleID,
		permissionID: permissionID,
		effect:       effect,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

func RehydrateRolePermission(
	roleID RoleID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	createdAt, updatedAt time.Time,
) (RolePermission, error) {
	if !effect.Valid() {
		return RolePermission{}, ErrInvalidPermissionEffect
	}
	return RolePermission{
		roleID:       roleID,
		permissionID: permissionID,
		effect:       effect,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}, nil
}

func (grant RolePermission) RoleID() RoleID { return grant.roleID }

func (grant RolePermission) PermissionID() PermissionID { return grant.permissionID }

func (grant RolePermission) Effect() enums.PermissionEffect { return grant.effect }

func (grant RolePermission) CreatedAt() time.Time { return grant.createdAt }

func (grant RolePermission) UpdatedAt() time.Time { return grant.updatedAt }

func NewUserPermission(
	userID UserID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	createdAt time.Time,
) (UserPermission, error) {
	if !effect.Valid() {
		return UserPermission{}, ErrInvalidPermissionEffect
	}
	return UserPermission{
		userID:       userID,
		permissionID: permissionID,
		effect:       effect,
		grantedBy:    grantedBy,
		createdAt:    createdAt,
		updatedAt:    createdAt,
	}, nil
}

func RehydrateUserPermission(
	userID UserID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	createdAt, updatedAt time.Time,
) (UserPermission, error) {
	if !effect.Valid() {
		return UserPermission{}, ErrInvalidPermissionEffect
	}
	return UserPermission{
		userID:       userID,
		permissionID: permissionID,
		effect:       effect,
		grantedBy:    grantedBy,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}, nil
}

func (grant UserPermission) UserID() UserID                 { return grant.userID }
func (grant UserPermission) PermissionID() PermissionID     { return grant.permissionID }
func (grant UserPermission) Effect() enums.PermissionEffect { return grant.effect }
func (grant UserPermission) GrantedBy() UserID              { return grant.grantedBy }
func (grant UserPermission) CreatedAt() time.Time           { return grant.createdAt }
func (grant UserPermission) UpdatedAt() time.Time           { return grant.updatedAt }
