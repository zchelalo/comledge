package middleware

import (
	"context"
	"net/http"

	"go.uber.org/zap"
)

type loggerContextKey struct{}

func LoggerFrom(ctx context.Context) *zap.Logger {
	logger, ok := ctx.Value(loggerContextKey{}).(*zap.Logger)
	if !ok || logger == nil {
		return zap.NewNop()
	}
	return logger
}

func (m *Middleware) InjectLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger := m.Log
		if requestID := RequestIDFrom(r.Context()); requestID != "" {
			logger = logger.With(zap.String("request_id", requestID))
		}

		ctx := context.WithValue(r.Context(), loggerContextKey{}, logger)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
