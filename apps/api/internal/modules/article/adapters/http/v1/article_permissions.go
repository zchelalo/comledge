package v1

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserpermission"
)

func (handler *Handler) SetArticleUserPermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetUserPermission.Execute(
			r.Context(),
			setuserpermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveArticleUserPermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserPermission.Execute(
			r.Context(),
			removeuserpermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetArticleRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.SetRolePermission.Execute(
			r.Context(),
			setrolepermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveArticleRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, articleID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRolePermission.Execute(
			r.Context(),
			removerolepermission.Command{
				ActorID:      actorID,
				ArticleID:    articleID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}
