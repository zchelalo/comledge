package domain

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type VersionLink struct {
	sourceVersionID VersionID
	targetArticleID ArticleID
	createdAt       time.Time
}

func NewVersionLink(sourceVersionID VersionID, targetArticleID ArticleID, createdAt time.Time) VersionLink {
	return VersionLink{sourceVersionID: sourceVersionID, targetArticleID: targetArticleID, createdAt: createdAt}
}

func (link VersionLink) SourceVersionID() VersionID { return link.sourceVersionID }
func (link VersionLink) TargetArticleID() ArticleID { return link.targetArticleID }
func (link VersionLink) CreatedAt() time.Time       { return link.createdAt }

type UserPermission struct {
	articleID    ArticleID
	userID       UserID
	permissionID PermissionID
	effect       enums.PermissionEffect
	grantedBy    UserID
	createdAt    time.Time
	updatedAt    time.Time
}

func NewUserPermission(
	articleID ArticleID,
	userID UserID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (UserPermission, error) {
	if !effect.Valid() {
		return UserPermission{}, ErrInvalidPermissionEffect
	}
	return UserPermission{
		articleID:    articleID,
		userID:       userID,
		permissionID: permissionID,
		effect:       effect,
		grantedBy:    grantedBy,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

func (grant UserPermission) ArticleID() ArticleID           { return grant.articleID }
func (grant UserPermission) UserID() UserID                 { return grant.userID }
func (grant UserPermission) PermissionID() PermissionID     { return grant.permissionID }
func (grant UserPermission) Effect() enums.PermissionEffect { return grant.effect }
func (grant UserPermission) GrantedBy() UserID              { return grant.grantedBy }
func (grant UserPermission) CreatedAt() time.Time           { return grant.createdAt }
func (grant UserPermission) UpdatedAt() time.Time           { return grant.updatedAt }

type RolePermission struct {
	articleID    ArticleID
	roleID       RoleID
	permissionID PermissionID
	effect       enums.PermissionEffect
	grantedBy    UserID
	createdAt    time.Time
	updatedAt    time.Time
}

func NewRolePermission(
	articleID ArticleID,
	roleID RoleID,
	permissionID PermissionID,
	effect enums.PermissionEffect,
	grantedBy UserID,
	now time.Time,
) (RolePermission, error) {
	if !effect.Valid() {
		return RolePermission{}, ErrInvalidPermissionEffect
	}
	return RolePermission{
		articleID:    articleID,
		roleID:       roleID,
		permissionID: permissionID,
		effect:       effect,
		grantedBy:    grantedBy,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

func (grant RolePermission) ArticleID() ArticleID           { return grant.articleID }
func (grant RolePermission) RoleID() RoleID                 { return grant.roleID }
func (grant RolePermission) PermissionID() PermissionID     { return grant.permissionID }
func (grant RolePermission) Effect() enums.PermissionEffect { return grant.effect }
func (grant RolePermission) GrantedBy() UserID              { return grant.grantedBy }
func (grant RolePermission) CreatedAt() time.Time           { return grant.createdAt }
func (grant RolePermission) UpdatedAt() time.Time           { return grant.updatedAt }
