package v1

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removerolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/removeusertypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setrolelevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setroletypepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setuserlevelpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/setusertypepermission"
)

func (handler *Handler) SetUserTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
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
		handler.SetUserTypePermission.Execute(
			r.Context(),
			setusertypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveUserTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserTypePermission.Execute(
			r.Context(),
			removeusertypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetRoleTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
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
		handler.SetRoleTypePermission.Execute(
			r.Context(),
			setroletypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveRoleTypePermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRoleTypePermission.Execute(
			r.Context(),
			removeroletypepermission.Command{
				ActorID:      actorID,
				TypeID:       scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetUserLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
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
		handler.SetUserLevelPermission.Execute(
			r.Context(),
			setuserlevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveUserLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "userId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveUserLevelPermission.Execute(
			r.Context(),
			removeuserlevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				UserID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}

func (handler *Handler) SetRoleLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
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
		handler.SetRoleLevelPermission.Execute(
			r.Context(),
			setrolelevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
				Effect:       value,
			},
		),
	)
}

func (handler *Handler) RemoveRoleLevelPermissionHandler(w http.ResponseWriter, r *http.Request) {
	actorID, scopeID, targetID, permissionID, ok := permissionIDs(w, r, "roleId")
	if !ok {
		return
	}
	noContent(
		w,
		r,
		handler.RemoveRoleLevelPermission.Execute(
			r.Context(),
			removerolelevelpermission.Command{
				ActorID:      actorID,
				LevelID:      scopeID,
				RoleID:       targetID,
				PermissionID: permissionID,
			},
		),
	)
}
