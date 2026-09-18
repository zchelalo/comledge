package domain

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type ScopedPermission struct {
	userID       *UserID
	roleID       *RoleID
	typeID       *ArticleTypeID
	levelID      *ArticleLevelID
	permissionID PermissionID
	effect       enums.PermissionEffect
	grantedBy    UserID
	createdAt    time.Time
	updatedAt    time.Time
}

func NewUserTypePermission(
	userID UserID,
	typeID ArticleTypeID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (ScopedPermission, error) {
	return newScopedPermission(&userID, nil, &typeID, nil, permissionID, effect, grantedBy, now)
}

func NewRoleTypePermission(
	roleID RoleID,
	typeID ArticleTypeID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (ScopedPermission, error) {
	return newScopedPermission(nil, &roleID, &typeID, nil, permissionID, effect, grantedBy, now)
}

func NewUserLevelPermission(
	userID UserID,
	levelID ArticleLevelID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (ScopedPermission, error) {
	return newScopedPermission(&userID, nil, nil, &levelID, permissionID, effect, grantedBy, now)
}

func NewRoleLevelPermission(
	roleID RoleID,
	levelID ArticleLevelID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (ScopedPermission, error) {
	return newScopedPermission(nil, &roleID, nil, &levelID, permissionID, effect, grantedBy, now)
}

func newScopedPermission(
	userID *UserID,
	roleID *RoleID,
	typeID *ArticleTypeID,
	levelID *ArticleLevelID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (ScopedPermission, error) {
	if !effect.Valid() {
		return ScopedPermission{}, ErrInvalidPermissionEffect
	}
	return ScopedPermission{
		userID:       userID,
		roleID:       roleID,
		typeID:       typeID,
		levelID:      levelID,
		permissionID: permissionID,
		effect:       effect,
		grantedBy:    grantedBy,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

func (permission ScopedPermission) UserID() *UserID                { return permission.userID }
func (permission ScopedPermission) RoleID() *RoleID                { return permission.roleID }
func (permission ScopedPermission) TypeID() *ArticleTypeID         { return permission.typeID }
func (permission ScopedPermission) LevelID() *ArticleLevelID       { return permission.levelID }
func (permission ScopedPermission) PermissionID() PermissionID     { return permission.permissionID }
func (permission ScopedPermission) Effect() enums.PermissionEffect { return permission.effect }
func (permission ScopedPermission) GrantedBy() UserID              { return permission.grantedBy }
func (permission ScopedPermission) CreatedAt() time.Time           { return permission.createdAt }
func (permission ScopedPermission) UpdatedAt() time.Time           { return permission.updatedAt }
