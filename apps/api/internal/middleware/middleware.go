package middleware

import (
	"net/http"
	"strings"

	"go.uber.org/zap"
)

type Middleware struct {
	Log            *zap.Logger
	allowedOrigins map[string]struct{}
}

func New(log *zap.Logger, allowedOrigins string) *Middleware {
	if log == nil {
		log = zap.NewNop()
	}

	origins := make(map[string]struct{})
	for _, origin := range strings.Split(allowedOrigins, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			origins[origin] = struct{}{}
		}
	}

	return &Middleware{Log: log, allowedOrigins: origins}
}

func ApplyMiddlewares(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
