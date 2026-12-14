package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func actor(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := middleware.SubjectIDFrom(r.Context())
	if !ok {
		response.WriteError(
			w,
			401,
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
			400,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return uuid.Nil(), false
	}
	return id, true
}

func optionalID(w http.ResponseWriter, r *http.Request, raw string) (*uuid.UUID, bool) {
	id, err := parse.OptionalUUID(raw)
	if err != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return nil, false
	}
	return id, true
}

func requiredID(w http.ResponseWriter, r *http.Request, raw string) (uuid.UUID, bool) {
	id, err := parse.UUID(raw)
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

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	if json.NewDecoder(r.Body).Decode(target) != nil {
		response.WriteError(
			w,
			400,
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
			400,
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
			400,
			response.APIError{Code: "invalid_permission_effect", Message: "permission effect must be allow or deny"},
			middleware.RequestIDFrom(r.Context()),
		)
		return "", false
	}
	return value, true
}

func noContent(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func stringID[T interface{ String() string }](value *T) *string {
	if value == nil {
		return nil
	}
	text := (*value).String()
	return &text
}
