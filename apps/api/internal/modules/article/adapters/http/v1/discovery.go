package v1

import (
	"net/http"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listcreateoptions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectory"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listoptions"
	"github.com/zchelalo/comledge/apps/api/pkg/meta"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

func (handler *Handler) ListArticleOptions(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	if kind != "types" && kind != "levels" && kind != "sections" {
		response.WriteError(
			w,
			http.StatusNotFound,
			response.APIError{Code: "not_found", Message: "article options not found"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	if r.URL.Query().Get("intent") == "create" && kind != "sections" {
		handler.listCreateOptions(w, r, actorID, kind, pageSize)
		return
	}
	result, err := handler.ListOptions.Execute(
		r.Context(),
		listoptions.Command{
			ActorID: actorID,
			Kind:    kind,
			Search:  r.URL.Query().Get("search"),
			Cursor:  r.URL.Query().Get("cursor"),
			Limit:   pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	data := map[string]any{}
	switch kind {
	case "types":
		items := make([]typeResponse, 0, len(result.Types))
		for _, item := range result.Types {
			items = append(items, toType(item))
		}
		data["article_types"] = items
	case "levels":
		items := make([]levelResponse, 0, len(result.Levels))
		for _, item := range result.Levels {
			items = append(items, toLevel(item))
		}
		data["article_levels"] = items
	case "sections":
		items := make([]sectionResponse, 0, len(result.Sections))
		for _, item := range result.Sections {
			items = append(items, toSection(item))
		}
		data["sections"] = items
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		data,
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) listCreateOptions(
	w http.ResponseWriter,
	r *http.Request,
	actorID uuid.UUID,
	kind string,
	pageSize int32,
) {
	command := listcreateoptions.Command{
		ActorID: actorID,
		Kind:    kind,
		Search:  r.URL.Query().Get("search"),
		Cursor:  r.URL.Query().Get("cursor"),
		Limit:   pageSize,
	}
	if kind == "levels" {
		typeID, ok := requiredID(w, r, r.URL.Query().Get("article_type_id"))
		if !ok {
			return
		}
		command.ArticleTypeID = typeID
	}
	result, err := handler.ListCreateOptions.Execute(r.Context(), command)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	data := map[string]any{}
	switch kind {
	case "types":
		items := make([]typeResponse, 0, len(result.Types))
		for _, item := range result.Types {
			items = append(items, toType(item))
		}
		data["article_types"] = items
	case "levels":
		items := make([]levelResponse, 0, len(result.Levels))
		for _, item := range result.Levels {
			items = append(items, toLevel(item))
		}
		data["article_levels"] = items
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		data,
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}

func (handler *Handler) ListArticleDirectory(w http.ResponseWriter, r *http.Request) {
	actorID, ok := actor(w, r)
	if !ok {
		return
	}
	articleID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	pageSize, ok := limit(w, r, handler.defaultLimit)
	if !ok {
		return
	}
	kind := r.PathValue("kind")
	if kind != "users" && kind != "roles" && kind != "permissions" {
		response.WriteError(
			w,
			http.StatusNotFound,
			response.APIError{Code: "not_found", Message: "article directory not found"},
			middleware.RequestIDFrom(r.Context()),
		)
		return
	}
	result, err := handler.ListDirectory.Execute(
		r.Context(),
		listdirectory.Command{
			ActorID:   actorID,
			ArticleID: articleID,
			Kind:      kind,
			Search:    r.URL.Query().Get("search"),
			Cursor:    r.URL.Query().Get("cursor"),
			Limit:     pageSize,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	data := map[string]any{}
	switch kind {
	case "users":
		items := make([]map[string]any, 0, len(result.Users))
		for _, item := range result.Users {
			items = append(items, map[string]any{
				"id": item.ID.String(), "email": item.Email, "display_name": item.DisplayName,
			})
		}
		data["users"] = items
	case "roles":
		items := make([]map[string]any, 0, len(result.Roles))
		for _, item := range result.Roles {
			items = append(items, map[string]any{
				"id": item.ID.String(), "key": item.Key, "name": item.Name,
				"description": item.Description,
				"created_at":  item.CreatedAt.UTC().Format(time.RFC3339),
				"updated_at":  item.UpdatedAt.UTC().Format(time.RFC3339),
			})
		}
		data["roles"] = items
	case "permissions":
		items := make([]map[string]any, 0, len(result.Permissions))
		for _, item := range result.Permissions {
			scopes := permissions.Scopes(item.Key)
			items = append(items, map[string]any{
				"id": item.ID.String(), "key": item.Key, "description": item.Description,
				"scopes":     scopes,
				"created_at": item.CreatedAt.UTC().Format(time.RFC3339),
				"updated_at": item.UpdatedAt.UTC().Format(time.RFC3339),
			})
		}
		data["permissions"] = items
	}
	response.WriteJSON(
		w,
		http.StatusOK,
		data,
		meta.New(result.NextCursor, result.PrevCursor, pageSize),
		middleware.RequestIDFrom(r.Context()),
	)
}
