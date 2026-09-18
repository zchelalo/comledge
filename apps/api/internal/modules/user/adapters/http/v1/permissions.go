package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listrolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listuserpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/listuserroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setpermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/setrolepermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type permissionBatchRequest struct {
	Grants []permissionGrantRequest `json:"grants"`
}

type assignedPermissionResponse struct {
	PermissionID string                 `json:"permission_id"`
	Key          string                 `json:"key"`
	Effect       enums.PermissionEffect `json:"effect"`
	GrantedBy    *string                `json:"granted_by,omitempty"`
	CreatedAt    string                 `json:"created_at"`
	UpdatedAt    string                 `json:"updated_at"`
}

type assignedRoleResponse struct {
	RoleID     string `json:"role_id"`
	Key        string `json:"key"`
	Name       string `json:"name"`
	AssignedBy string `json:"assigned_by"`
	CreatedAt  string `json:"created_at"`
}

type permissionGrantRequest struct {
	PermissionID string `json:"permission_id"`
	Effect       string `json:"effect"`
}

func (handler *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	result, err := handler.listPermissionsUC.Execute(
		r.Context(),
		listpermissions.Command{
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
	items := make([]permissionResponse, 0, len(result.Permissions))
	for _, item := range result.Permissions {
		items = append(items, toPermission(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"permissions": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) SetPermissions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	body, ok := decodePermissionBatch(w, r)
	if !ok {
		return
	}
	grants := make([]setpermissions.Grant, 0, len(body))
	for _, item := range body {
		grants = append(grants, setpermissions.Grant{PermissionID: item.id, Effect: item.effect})
	}
	writeNoContent(
		w,
		r,
		handler.setPermissionsUC.Execute(
			r.Context(),
			setpermissions.Command{ActorID: actorID, UserID: userID, Grants: grants},
		),
	)
}

func (handler *Handler) ListUserPermissions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.listUserPermissionsUC.Execute(
		r.Context(),
		listuserpermissions.Command{ActorID: actorID, UserID: userID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]assignedPermissionResponse, 0, len(result))
	for _, item := range result {
		items = append(items, assignedPermission(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"permissions": items},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListUserRoles(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	userID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.listUserRolesUC.Execute(r.Context(), listuserroles.Command{ActorID: actorID, UserID: userID})
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]assignedRoleResponse, 0, len(result))
	for _, item := range result {
		items = append(
			items,
			assignedRoleResponse{
				RoleID:     item.RoleID.String(),
				Key:        item.RoleKey,
				Name:       item.RoleName,
				AssignedBy: item.AssignedBy.String(),
				CreatedAt:  item.CreatedAt.UTC().Format(time.RFC3339),
			},
		)
	}
	response.WriteJSON(w, http.StatusOK, map[string]any{"roles": items}, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) ListRolePermissions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	result, err := handler.listRolePermissionsUC.Execute(
		r.Context(),
		listrolepermissions.Command{ActorID: actorID, RoleID: roleID},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]assignedPermissionResponse, 0, len(result))
	for _, item := range result {
		items = append(items, assignedPermission(item))
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		map[string]any{"permissions": items},
		nil,
		middleware.RequestIDFrom(r.Context()),
	)
}

func assignedPermission(item ports.PermissionGrantView) assignedPermissionResponse {
	result := assignedPermissionResponse{
		PermissionID: item.PermissionID.String(),
		Key:          item.PermissionKey,
		Effect:       item.Effect,
		CreatedAt:    item.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    item.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if item.GrantedBy != nil {
		value := item.GrantedBy.String()
		result.GrantedBy = &value
	}
	return result
}

func (handler *Handler) SetRolePermissions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	roleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	body, ok := decodePermissionBatch(w, r)
	if !ok {
		return
	}
	grants := make([]setrolepermissions.Grant, 0, len(body))
	for _, item := range body {
		grants = append(grants, setrolepermissions.Grant{PermissionID: item.id, Effect: item.effect})
	}
	writeNoContent(
		w,
		r,
		handler.setRolePermissionsUC.Execute(
			r.Context(),
			setrolepermissions.Command{ActorID: actorID, RoleID: roleID, Grants: grants},
		),
	)
}

type decodedPermissionGrant struct {
	id     uuid.UUID
	effect enums.PermissionEffect
}

func decodePermissionBatch(w http.ResponseWriter, r *http.Request) ([]decodedPermissionGrant, bool) {
	var body permissionBatchRequest
	if !decode(w, r, &body) {
		return nil, false
	}
	result := make([]decodedPermissionGrant, 0, len(body.Grants))
	for _, item := range body.Grants {
		id, err := parse.UUID(item.PermissionID)
		if err != nil {
			response.WriteError(
				w,
				http.StatusBadRequest,
				response.APIError{Code: "invalid_id", Message: "invalid permission id"},
				middleware.RequestIDFrom(r.Context()),
			)
			return nil, false
		}
		effect, err := enums.ParsePermissionEffect(item.Effect)
		if err != nil {
			response.WriteError(
				w,
				http.StatusBadRequest,
				response.APIError{
					Code:    "invalid_permission_effect",
					Message: "permission effect must be allow or deny",
				},
				middleware.RequestIDFrom(r.Context()),
			)
			return nil, false
		}
		result = append(result, decodedPermissionGrant{id: id, effect: effect})
	}
	return result, true
}
