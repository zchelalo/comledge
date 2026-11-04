package v1

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
)

type Router struct {
	handler    *Handler
	middleware *middleware.Middleware
}

func NewRouter(handler *Handler, middleware *middleware.Middleware) *Router {
	return &Router{handler: handler, middleware: middleware}
}

func (router *Router) Register(mux *http.ServeMux) {
	auth := router.middleware.Auth
	h := router.handler
	mux.Handle("POST /articles", auth(http.HandlerFunc(h.CreateArticle)))
	mux.Handle("GET /articles", auth(http.HandlerFunc(h.ListArticles)))
	mux.Handle("GET /articles/{id}", auth(http.HandlerFunc(h.GetArticle)))
	mux.Handle("GET /article-options/{kind}", auth(http.HandlerFunc(h.ListArticleOptions)))
	mux.Handle("GET /articles/{id}/directory/{kind}", auth(http.HandlerFunc(h.ListArticleDirectory)))
	mux.Handle("PATCH /articles/{id}", auth(http.HandlerFunc(h.EditArticle)))
	mux.Handle("PATCH /articles/{id}/identity", auth(http.HandlerFunc(h.RenameArticle)))
	mux.Handle("POST /articles/{id}/publish", auth(http.HandlerFunc(h.PublishArticle)))
	mux.Handle("POST /articles/{id}/archive", auth(http.HandlerFunc(h.ArchiveArticle)))
	mux.Handle("DELETE /articles/{id}", auth(http.HandlerFunc(h.DeleteArticle)))
	mux.Handle("PATCH /articles/{id}/owner", auth(http.HandlerFunc(h.ReassignOwnerHandler)))
	mux.Handle("POST /articles/{id}/exports", auth(http.HandlerFunc(h.ExportArticle)))
	mux.Handle("POST /articles/{id}/files", auth(http.HandlerFunc(h.RequestFileUpload)))
	mux.Handle("GET /articles/{id}/files", auth(http.HandlerFunc(h.ListArticleFiles)))
	mux.Handle("POST /articles/{id}/files/{fileId}/confirm", auth(http.HandlerFunc(h.ConfirmFileUpload)))
	mux.Handle("GET /articles/{id}/files/{fileId}", auth(http.HandlerFunc(h.GetArticleFile)))
	mux.Handle("DELETE /articles/{id}/files/{fileId}", auth(http.HandlerFunc(h.DeleteArticleFile)))
	mux.Handle(
		"GET /articles/{id}/external-links",
		auth(http.HandlerFunc(h.ListArticleExternalLinks)),
	)
	mux.Handle(
		"POST /articles/{id}/external-links",
		auth(http.HandlerFunc(h.CreateArticleExternalLink)),
	)
	mux.Handle(
		"DELETE /articles/{id}/external-links/{linkId}",
		auth(http.HandlerFunc(h.DeleteArticleExternalLink)),
	)
	mux.Handle("GET /articles/{id}/permissions", auth(http.HandlerFunc(h.ListArticleACLHandler)))
	mux.Handle(
		"PUT /articles/{id}/users/{userId}/permissions",
		auth(http.HandlerFunc(h.SetArticleUserPermissionsHandler)),
	)
	mux.Handle(
		"PUT /articles/{id}/roles/{roleId}/permissions",
		auth(http.HandlerFunc(h.SetArticleRolePermissionsHandler)),
	)
	mux.Handle(
		"PUT /articles/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetArticleUserPermission)),
	)
	mux.Handle(
		"DELETE /articles/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveArticleUserPermission)),
	)
	mux.Handle(
		"PUT /articles/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetArticleRolePermission)),
	)
	mux.Handle(
		"DELETE /articles/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveArticleRolePermission)),
	)
	mux.Handle("POST /article-types", auth(http.HandlerFunc(h.CreateTypeHandler)))
	mux.Handle("GET /article-types", auth(http.HandlerFunc(h.ListTypesHandler)))
	mux.Handle("GET /article-types/{id}", auth(http.HandlerFunc(h.GetTypeHandler)))
	mux.Handle("PATCH /article-types/{id}", auth(http.HandlerFunc(h.UpdateTypeHandler)))
	mux.Handle("DELETE /article-types/{id}", auth(http.HandlerFunc(h.DeleteTypeHandler)))
	mux.Handle("GET /article-types/{id}/permissions", auth(http.HandlerFunc(h.ListArticleTypeACLHandler)))
	mux.Handle(
		"PUT /article-types/{id}/users/{userId}/permissions",
		auth(http.HandlerFunc(h.SetUserTypePermissionsHandler)),
	)
	mux.Handle(
		"PUT /article-types/{id}/roles/{roleId}/permissions",
		auth(http.HandlerFunc(h.SetRoleTypePermissionsHandler)),
	)
	mux.Handle(
		"PUT /article-types/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetUserTypePermissionHandler)),
	)
	mux.Handle(
		"DELETE /article-types/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveUserTypePermissionHandler)),
	)
	mux.Handle(
		"PUT /article-types/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetRoleTypePermissionHandler)),
	)
	mux.Handle(
		"DELETE /article-types/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveRoleTypePermissionHandler)),
	)
	mux.Handle("POST /article-levels", auth(http.HandlerFunc(h.CreateLevelHandler)))
	mux.Handle("GET /article-levels", auth(http.HandlerFunc(h.ListLevelsHandler)))
	mux.Handle("GET /article-levels/{id}", auth(http.HandlerFunc(h.GetLevelHandler)))
	mux.Handle("PATCH /article-levels/{id}", auth(http.HandlerFunc(h.UpdateLevelHandler)))
	mux.Handle("DELETE /article-levels/{id}", auth(http.HandlerFunc(h.DeleteLevelHandler)))
	mux.Handle("GET /article-levels/{id}/permissions", auth(http.HandlerFunc(h.ListArticleLevelACLHandler)))
	mux.Handle(
		"PUT /article-levels/{id}/users/{userId}/permissions",
		auth(http.HandlerFunc(h.SetUserLevelPermissionsHandler)),
	)
	mux.Handle(
		"PUT /article-levels/{id}/roles/{roleId}/permissions",
		auth(http.HandlerFunc(h.SetRoleLevelPermissionsHandler)),
	)
	mux.Handle(
		"PUT /article-levels/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetUserLevelPermissionHandler)),
	)
	mux.Handle(
		"DELETE /article-levels/{id}/users/{userId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveUserLevelPermissionHandler)),
	)
	mux.Handle(
		"PUT /article-levels/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.SetRoleLevelPermissionHandler)),
	)
	mux.Handle(
		"DELETE /article-levels/{id}/roles/{roleId}/permissions/{permissionId}",
		auth(http.HandlerFunc(h.RemoveRoleLevelPermissionHandler)),
	)
	mux.Handle("GET /sections", auth(http.HandlerFunc(h.ListSectionsHandler)))
	mux.Handle("POST /sections", auth(http.HandlerFunc(h.CreateSectionHandler)))
	mux.Handle("GET /sections/{id}", auth(http.HandlerFunc(h.GetSectionHandler)))
	mux.Handle("PATCH /sections/{id}", auth(http.HandlerFunc(h.UpdateSectionHandler)))
	mux.Handle("DELETE /sections/{id}", auth(http.HandlerFunc(h.DeleteSectionHandler)))
}
