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
	mux.Handle("GET /users", auth(http.HandlerFunc(router.handler.ListUsers)))
	mux.Handle("POST /users", auth(http.HandlerFunc(router.handler.CreateUser)))
	mux.Handle("GET /users/me", auth(http.HandlerFunc(router.handler.GetCurrentUser)))
	mux.Handle("GET /users/me/capabilities", auth(http.HandlerFunc(router.handler.ListCurrentUserCapabilities)))
	mux.Handle("PATCH /users/me", auth(http.HandlerFunc(router.handler.UpdateCurrentUser)))
	mux.Handle("GET /users/{id}", auth(http.HandlerFunc(router.handler.GetUser)))
	mux.Handle("GET /users/{id}/permissions", auth(http.HandlerFunc(router.handler.ListUserPermissions)))
	mux.Handle("GET /users/{id}/roles", auth(http.HandlerFunc(router.handler.ListUserRoles)))
	mux.Handle("PATCH /users/{id}", auth(http.HandlerFunc(router.handler.UpdateUser)))
	mux.Handle("DELETE /users/{id}", auth(http.HandlerFunc(router.handler.DeactivateUser)))
	mux.Handle("POST /users/{id}/restore", auth(http.HandlerFunc(router.handler.RestoreUser)))
	mux.Handle("POST /users/{id}/password", auth(http.HandlerFunc(router.handler.RotateUserPassword)))
	mux.Handle("PUT /users/{id}/roles/{roleId}", auth(http.HandlerFunc(router.handler.AssignRole)))
	mux.Handle("DELETE /users/{id}/roles/{roleId}", auth(http.HandlerFunc(router.handler.RemoveRole)))
	mux.Handle("PUT /users/{id}/permissions/{permissionId}", auth(http.HandlerFunc(router.handler.SetPermission)))
	mux.Handle("PUT /users/{id}/permissions", auth(http.HandlerFunc(router.handler.SetPermissions)))
	mux.Handle("DELETE /users/{id}/permissions/{permissionId}", auth(http.HandlerFunc(router.handler.RemovePermission)))
	mux.Handle("GET /roles", auth(http.HandlerFunc(router.handler.ListRoles)))
	mux.Handle("GET /roles/{id}", auth(http.HandlerFunc(router.handler.GetRole)))
	mux.Handle("GET /roles/{id}/permissions", auth(http.HandlerFunc(router.handler.ListRolePermissions)))
	mux.Handle("POST /roles", auth(http.HandlerFunc(router.handler.CreateRole)))
	mux.Handle("PATCH /roles/{id}", auth(http.HandlerFunc(router.handler.UpdateRole)))
	mux.Handle("DELETE /roles/{id}", auth(http.HandlerFunc(router.handler.DeleteRole)))
	mux.Handle("PUT /roles/{id}/permissions/{permissionId}", auth(http.HandlerFunc(router.handler.SetRolePermission)))
	mux.Handle("PUT /roles/{id}/permissions", auth(http.HandlerFunc(router.handler.SetRolePermissions)))
	mux.Handle(
		"DELETE /roles/{id}/permissions/{permissionId}",
		auth(http.HandlerFunc(router.handler.RemoveRolePermission)),
	)
	mux.Handle("GET /permissions", auth(http.HandlerFunc(router.handler.ListPermissions)))
}
