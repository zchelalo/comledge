package middleware

import (
	"net/http"

	"github.com/zchelalo/comledge/apps/api/pkg/response"
	"go.uber.org/zap"
)

func (m *Middleware) Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				logger := m.Log
				if requestID := RequestIDFrom(r.Context()); requestID != "" {
					logger = logger.With(zap.String("request_id", requestID))
				}
				logger.Error("panic recovered", zap.Any("panic", recovered))
				response.WriteError(w, http.StatusInternalServerError, response.APIError{
					Code:    "internal_error",
					Message: "internal server error",
				}, RequestIDFrom(r.Context()))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
