package v1

import (
	"net/http"
	"strconv"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/application/listbyentity"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/parse"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

type Router struct {
	useCase      *listbyentity.UseCase
	defaultLimit int32
	middleware   *middleware.Middleware
}

func NewRouter(useCase *listbyentity.UseCase, defaultLimit int32, middleware *middleware.Middleware) *Router {
	return &Router{useCase: useCase, defaultLimit: defaultLimit, middleware: middleware}
}

func (router *Router) Register(mux *http.ServeMux) {
	mux.Handle("GET /audit/{entityType}/{entityId}", router.middleware.Auth(http.HandlerFunc(router.ListByEntity)))
}

type eventResponse struct {
	ID          string  `json:"id"`
	ActorUserID *string `json:"actor_user_id,omitempty"`
	Action      string  `json:"action"`
	EntityType  string  `json:"entity_type"`
	EntityID    *string `json:"entity_id,omitempty"`
	Metadata    any     `json:"metadata"`
	CreatedAt   string  `json:"created_at"`
}

func (router *Router) ListByEntity(w http.ResponseWriter, r *http.Request) {
	actorID, ok := middleware.SubjectIDFrom(r.Context())
	if !ok {
		response.WriteError(
			w,
			401,
			response.APIError{Code: "unauthorized", Message: "subject id not found in context"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	entityID, err := parse.UUID(r.PathValue("entityId"))
	if err != nil {
		response.WriteError(
			w,
			400,
			response.APIError{Code: "invalid_id", Message: "invalid resource id"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	pageSize := router.defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || value <= 0 {
			response.WriteError(
				w,
				400,
				response.APIError{Code: "invalid_limit", Message: "limit must be greater than 0"},
				middleware.RequestIDFrom(r.Context()),
			)
			return
		}
		pageSize = int32(value)
	}
	result, err := router.useCase.Execute(
		r.Context(),
		listbyentity.Command{
			ActorID:    actorID,
			EntityType: r.PathValue("entityType"),
			EntityID:   entityID,
			Cursor:     r.URL.Query().Get("cursor"),
			Limit:      pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	items := make([]eventResponse, 0, len(result.Events))
	for _, item := range result.Events {
		items = append(items, toEvent(item))
	}
	response.WriteJSON(
		w,
		200,
		map[string]any{"events": items},
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func toEvent(value domain.AuditEvent) eventResponse {
	result := eventResponse{
		ID:         value.ID().String(),
		Action:     value.Action(),
		EntityType: value.EntityType(),
		Metadata:   value.Metadata(),
		CreatedAt:  value.CreatedAt().UTC().Format(time.RFC3339),
	}
	if value.ActorUserID() != nil {
		text := value.ActorUserID().String()
		result.ActorUserID = &text
	}
	if value.EntityID() != nil {
		text := value.EntityID().String()
		result.EntityID = &text
	}
	return result
}
