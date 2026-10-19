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
	mux.HandleFunc("POST /auth/login", router.handler.Login)
	mux.HandleFunc("POST /auth/refresh", router.handler.Refresh)
	mux.Handle(
		"POST /auth/change-password",
		router.middleware.Auth(http.HandlerFunc(router.handler.ChangePassword)),
	)
	mux.Handle("POST /auth/logout", router.middleware.Auth(http.HandlerFunc(router.handler.Logout)))
}
