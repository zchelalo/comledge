package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	permissioncatalog "github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type userResponse struct {
	ID             string  `json:"id"`
	Email          string  `json:"email"`
	FirstName      string  `json:"first_name"`
	SecondName     string  `json:"second_name"`
	FirstLastName  string  `json:"first_last_name"`
	SecondLastName string  `json:"second_last_name"`
	DisplayName    string  `json:"display_name"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	DeletedAt      *string `json:"deleted_at,omitempty"`
}

type roleResponse struct {
	ID          string `json:"id"`
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type permissionResponse struct {
	ID          string                    `json:"id"`
	Key         string                    `json:"key"`
	Description string                    `json:"description"`
	CreatedAt   string                    `json:"created_at"`
	UpdatedAt   string                    `json:"updated_at"`
	Scopes      []permissioncatalog.Scope `json:"scopes"`
}

func actor(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := middleware.SubjectIDFrom(r.Context())
	if !ok {
		response.WriteError(
			w,
			http.StatusUnauthorized,
			response.APIError{Code: "unauthorized", Message: "subject id not found in context"},
			middleware.RequestIDFrom(r.Context()),
		)
	}
	return id, ok
}

func pathID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := parse.UUID(r.PathValue(name))
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return uuid.Nil(), false
	}
	return id, true
}

func writeInvalidID(w http.ResponseWriter, r *http.Request, message string) {
	response.WriteError(
		w,
		http.StatusBadRequest,
		response.APIError{Code: "invalid_id", Message: message},
		middleware.RequestIDFrom(r.Context()),
	)
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_json", Message: "invalid json body"},
			middleware.RequestIDFrom(r.Context()),
		)
		return false
	}
	return true
}

func limit(w http.ResponseWriter, r *http.Request, fallback int32) (int32, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return fallback, true
	}
	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value <= 0 {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_limit", Message: "limit must be greater than 0"},
			middleware.RequestIDFrom(r.Context()),
		)
		return 0, false
	}
	return int32(value), true
}

func effect(w http.ResponseWriter, r *http.Request) (enums.PermissionEffect, bool) {
	var body struct {
		Effect string `json:"effect"`
	}
	if !decode(w, r, &body) {
		return "", false
	}
	value, err := enums.ParsePermissionEffect(body.Effect)
	if err != nil {
		response.WriteError(
			w,
			http.StatusBadRequest,
			response.APIError{Code: "invalid_permission_effect", Message: "permission effect must be allow or deny"},
			middleware.RequestIDFrom(r.Context()),
		)
		return "", false
	}
	return value, true
}

func toUser(value domain.User) userResponse {
	result := userResponse{
		ID:             value.ID().String(),
		Email:          value.Email().String(),
		FirstName:      value.Name().FirstName(),
		SecondName:     value.Name().SecondName(),
		FirstLastName:  value.Name().FirstLastName(),
		SecondLastName: value.Name().SecondLastName(),
		DisplayName:    value.DisplayName(),
		CreatedAt:      value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:      value.UpdatedAt().UTC().Format(time.RFC3339),
	}
	if value.DeletedAt() != nil {
		formatted := value.DeletedAt().UTC().Format(time.RFC3339)
		result.DeletedAt = &formatted
	}
	return result
}

func toRole(value domain.Role) roleResponse {
	return roleResponse{
		ID:          value.ID().String(),
		Key:         value.Key().String(),
		Name:        value.Name().String(),
		Description: value.Description(),
		CreatedAt:   value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:   value.UpdatedAt().UTC().Format(time.RFC3339),
	}
}

func toPermission(value domain.Permission) permissionResponse {
	return permissionResponse{
		ID:          value.ID().String(),
		Key:         value.Key().String(),
		Description: value.Description(),
		CreatedAt:   value.CreatedAt().UTC().Format(time.RFC3339),
		UpdatedAt:   value.UpdatedAt().UTC().Format(time.RFC3339),
		Scopes:      permissioncatalog.Scopes(value.Key().String()),
	}
}
