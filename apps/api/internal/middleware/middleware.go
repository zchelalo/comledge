package middleware

import (
	"net/http"
	"strings"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"go.uber.org/zap"
)

type Middleware struct {
	Log            *zap.Logger
	allowedOrigins map[string]struct{}
	verifier       ports.TokenVerifier
}

func New(log *zap.Logger, allowedOrigins string, verifiers ...ports.TokenVerifier) *Middleware {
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

	var verifier ports.TokenVerifier
	if len(verifiers) > 0 {
		verifier = verifiers[0]
	}
	return &Middleware{Log: log, allowedOrigins: origins, verifier: verifier}
}

func ApplyMiddlewares(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}
