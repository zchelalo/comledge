package v1

import (
	"net/http"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectorypermissions"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectoryroles"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/listdirectoryusers"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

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
	search := r.URL.Query().Get("search")
	cursor := r.URL.Query().Get("cursor")
	data := map[string]any{}
	var nextCursor, prevCursor string
	var err error
	switch kind {
	case "users":
		var result listdirectoryusers.Result
		result, err = handler.ListDirectoryUsers.Execute(
			r.Context(),
			listdirectoryusers.Command{
				ActorID:   actorID,
				ArticleID: articleID,
				Search:    search,
				Cursor:    cursor,
				Limit:     pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			items := make([]map[string]any, 0, len(result.Users))
			for _, item := range result.Users {
				items = append(items, map[string]any{
					"id":           item.ID.String(),
					"email":        item.Email,
					"display_name": item.DisplayName,
				})
			}
			data["users"] = items
		}
	case "roles":
		var result listdirectoryroles.Result
		result, err = handler.ListDirectoryRoles.Execute(
			r.Context(),
			listdirectoryroles.Command{
				ActorID:   actorID,
				ArticleID: articleID,
				Search:    search,
				Cursor:    cursor,
				Limit:     pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			items := make([]map[string]any, 0, len(result.Roles))
			for _, item := range result.Roles {
				items = append(items, map[string]any{
					"id":          item.ID.String(),
					"key":         item.Key,
					"name":        item.Name,
					"description": item.Description,
					"created_at":  item.CreatedAt.UTC().Format(time.RFC3339),
					"updated_at":  item.UpdatedAt.UTC().Format(time.RFC3339),
				})
			}
			data["roles"] = items
		}
	case "permissions":
		var result listdirectorypermissions.Result
		result, err = handler.ListDirectoryPermissions.Execute(
			r.Context(),
			listdirectorypermissions.Command{
				ActorID:   actorID,
				ArticleID: articleID,
				Search:    search,
				Cursor:    cursor,
				Limit:     pageSize,
			},
		)
		nextCursor, prevCursor = result.NextCursor, result.PrevCursor
		if err == nil {
			items := make([]map[string]any, 0, len(result.Permissions))
			for _, item := range result.Permissions {
				items = append(items, map[string]any{
					"id":          item.ID.String(),
					"key":         item.Key,
					"description": item.Description,
					"scopes":      permissions.Scopes(item.Key),
					"created_at":  item.CreatedAt.UTC().Format(time.RFC3339),
					"updated_at":  item.UpdatedAt.UTC().Format(time.RFC3339),
				})
			}
			data["permissions"] = items
		}
	}
	if err != nil {
		response.WriteAppError(w, err, middleware.RequestIDFrom(r.Context()))
		return
	}
	writeListResponse(w, r, data, nextCursor, prevCursor, pageSize)
}
