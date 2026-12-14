package middleware

import (
	"context"
	"net/http"
	"strings"

	"uuid"

	"go.uber.org/zap"
)

// AccessVerifier verifies an access token and returns the subject it belongs to.
// It is declared here so shared HTTP middleware does not depend on a business
// module; the composition root adapts the auth module implementation.
type AccessVerifier interface {
	VerifyAccess(ctx context.Context, token string) (uuid.UUID, error)
}

type Middleware struct {
	Log            *zap.Logger
	allowedOrigins map[string]struct{}
	verifier       AccessVerifier
}

func New(log *zap.Logger, allowedOrigins string, verifiers ...AccessVerifier) *Middleware {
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

	var verifier AccessVerifier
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
