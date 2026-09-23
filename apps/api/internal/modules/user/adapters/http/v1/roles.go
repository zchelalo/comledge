package v1

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/createrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/deleterole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/getrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/getrolebykey"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removerolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setrolepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/updaterole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) GetRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	raw := r.PathValue("id")
	var result domain.Role
	var err error
	if roleID, parseErr := uuid.Parse(raw); parseErr == nil {
		result, err = handler.getRoleUC.Execute(
			r.Context(),
			getrole.Command{ActorID: actorID, RoleID: roleID},
		)
		if err != nil && !errors.Is(err, ports.ErrRoleNotFound) {
			response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
			return
		}
	}
	if err != nil || result.ID().UUID() == uuid.Nil() {
		result, err = handler.getRoleByKeyUC.Execute(
			r.Context(),
			getrolebykey.Command{ActorID: actorID, RoleKey: raw},
		)
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"role": toRole(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

type roleBody struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (handler *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.listRolesUC.Execute(
		r.Context(),
		listroles.Command{
			ActorID: actorID,
			Search:  r.URL.Query().Get("search"),
			Cursor:  r.URL.Query().Get("cursor"),
			Limit:   pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]roleResponse, 0, len(result.Roles))
	for _, item := range result.Roles {
		items = append(items, toRole(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"roles": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body roleBody
	if !decode(w, r, &body) {
		return
	}
	result, err := handler.createRoleUC.Execute(
		r.Context(),
		createrole.Command{ActorID: actorID, Key: body.Key, Name: body.Name, Description: body.Description},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusCreated,
		map[string]any{"role": toRole(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body roleBody
	if !decode(w, r, &body) {
		return
	}
	writeNoContent(
		w,
		r,
		handler.updateRoleUC.Execute(
			r.Context(),
			updaterole.Command{
				ActorID:     actorID,
				RoleID:      roleID,
				Key:         body.Key,
				Name:        body.Name,
				Description: body.Description,
			},
		),
	)
}

func (handler *Handler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.deleteRoleUC.Execute(r.Context(), deleterole.Command{ActorID: actorID, RoleID: roleID}),
	)
}

func (handler *Handler) SetRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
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
		handler.setRolePermissionUC.Execute(
			r.Context(),
			setrolepermission.Command{ActorID: actorID, RoleID: roleID, PermissionID: permissionID, Effect: value},
		),
	)
}

func (handler *Handler) RemoveRolePermission(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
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
		handler.removeRolePermissionUC.Execute(
			r.Context(),
			removerolepermission.Command{ActorID: actorID, RoleID: roleID, PermissionID: permissionID},
		),
	)
}
