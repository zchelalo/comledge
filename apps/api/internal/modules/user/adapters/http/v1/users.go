package v1

import (
	"net/http"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/assignrole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/create"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/deactivate"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/get"
	userlist "github.com/zchelalo/comledge/apps/api/internal/modules/user/application/list"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listselfcapabilities"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removepermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/removerole"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/restore"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/rotatepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setpermission"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/update"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.listUsersUC.Execute(
		r.Context(),
		userlist.Command{
			ActorID: actorID,
			Search:  r.URL.Query().Get("search"),
			Cursor:  r.URL.Query().Get("cursor"),
			Status:  r.URL.Query().Get("status"),
			Limit:   pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]userResponse, 0, len(result.Users))
	for _, item := range result.Users {
		items = append(items, toUser(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"users": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

type createUserBody struct {
	Email          string                   `json:"email"`
	FirstName      string                   `json:"first_name"`
	SecondName     string                   `json:"second_name"`
	FirstLastName  string                   `json:"first_last_name"`
	SecondLastName string                   `json:"second_last_name"`
	RoleIDs        []string                 `json:"role_ids"`
	Grants         []permissionGrantRequest `json:"grants"`
}

func (handler *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body createUserBody
	if !decode(w, r, &body) {
		return
	}
	roleIDs := make([]uuid.UUID, 0, len(body.RoleIDs))
	for _, raw := range body.RoleIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeInvalidID(w, r, "invalid role id")
			return
		}
		roleIDs = append(roleIDs, id)
	}
	grants := make([]create.Grant, 0, len(body.Grants))
	for _, raw := range body.Grants {
		id, err := uuid.Parse(raw.PermissionID)
		if err != nil {
			writeInvalidID(w, r, "invalid permission id")
			return
		}
		effect, err := enums.ParsePermissionEffect(raw.Effect)
		if err != nil {
			response.WriteError(
				w,
				http.StatusBadRequest,
				response.APIError{Code: "invalid_permission_effect", Message: "permission effect must be allow or deny"},
				middleware.RequestIDFrom(r.Context()),
			)
			return
		}
		grants = append(grants, create.Grant{PermissionID: id, Effect: effect})
	}
	result, err := handler.createUserUC.Execute(
		r.Context(),
		create.Command{
			ActorID:        actorID,
			Email:          body.Email,
			FirstName:      body.FirstName,
			SecondName:     body.SecondName,
			FirstLastName:  body.FirstLastName,
			SecondLastName: body.SecondLastName,
			RoleIDs:        roleIDs,
			Grants:         grants,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"user":               toUser(result.User),
			"generated_password": result.GeneratedPassword,
		},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.getUserUC.Execute(r.Context(), get.Command{ActorID: actorID, UserID: userID})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"user": toUser(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	result, err := handler.getUserUC.Execute(
		r.Context(),
		get.Command{ActorID: actorID, UserID: actorID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"user": toUser(result)},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListCurrentUserCapabilities(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	capabilities, err := handler.listSelfCapabilitiesUC.Execute(
		r.Context(),
		listselfcapabilities.Command{ActorID: actorID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"capabilities": capabilities},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

type updateUserBody struct {
	Email          *string `json:"email"`
	FirstName      string  `json:"first_name"`
	SecondName     string  `json:"second_name"`
	FirstLastName  string  `json:"first_last_name"`
	SecondLastName string  `json:"second_last_name"`
}

func (handler *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var body updateUserBody
	if !decode(w, r, &body) {
		return
	}
	err := handler.updateUserUC.Execute(
		r.Context(),
		updateUserCommand(actorID, userID, body),
	)
	writeNoContent(w, r, err)
}

func (handler *Handler) UpdateCurrentUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	var body updateUserBody
	if !decode(w, r, &body) {
		return
	}
	err := handler.updateUserUC.Execute(
		r.Context(),
		updateUserCommand(actorID, actorID, body),
	)
	writeNoContent(w, r, err)
}

func updateUserCommand(actorID, userID uuid.UUID, body updateUserBody) update.Command {
	return update.Command{
		ActorID:        actorID,
		UserID:         userID,
		Email:          body.Email,
		FirstName:      body.FirstName,
		SecondName:     body.SecondName,
		FirstLastName:  body.FirstLastName,
		SecondLastName: body.SecondLastName,
	}
}

func (handler *Handler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.deactivateUserUC.Execute(r.Context(), deactivate.Command{ActorID: actorID, UserID: userID}),
	)
}

func (handler *Handler) RestoreUser(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	writeNoContent(
		w,
		r,
		handler.restoreUserUC.Execute(
			r.Context(),
			restore.Command{ActorID: actorID, UserID: userID},
		),
	)
}

func (handler *Handler) RotateUserPassword(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	generated, err := handler.rotatePasswordUC.Execute(
		r.Context(),
		rotatepassword.Command{ActorID: actorID, UserID: userID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"generated_password": generated},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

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
