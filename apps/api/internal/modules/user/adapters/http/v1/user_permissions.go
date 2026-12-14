package v1

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/assignrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removerole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setpermission"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) AssignRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "roleId")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.assignRoleUC.Execute(r.Context(), assignrole.Command{ActorID: actorID, UserID: userID, RoleID: roleID}),
	)
}

func (handler *Handler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "roleId")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.removeRoleUC.Execute(r.Context(), removerole.Command{ActorID: actorID, UserID: userID, RoleID: roleID}),
	)
}

func (handler *Handler) SetPermission(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	permissionID, ok := pathID(w, r, "permissionId")
	if !ok {
		return
	}
	value, ok := effect(w, r)
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.setPermissionUC.Execute(
			r.Context(),
			setpermission.Command{ActorID: actorID, UserID: userID, PermissionID: permissionID, Effect: value},
		),
	)
}

func (handler *Handler) RemovePermission(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	permissionID, ok := pathID(w, r, "permissionId")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.removePermissionUC.Execute(
			r.Context(),
			removepermission.Command{ActorID: actorID, UserID: userID, PermissionID: permissionID},
		),
	)
}

func writeNoContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
