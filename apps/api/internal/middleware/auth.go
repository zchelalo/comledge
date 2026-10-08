package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
	"go.uber.org/zap"
)

const (
	HeaderAuthMode    = "X-Auth-Mode"
	AuthModeMobile    = "mobile"
	HeaderAccessToken = "X-Access-Token"
	CookieAccessToken = "access_token"
)

type subjectIDContextKey struct{}

func (middleware *Middleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := RequestIDFrom(r.Context())
		token := accessToken(r)
		if token == "" {
			response.WriteError(
				w,
				http.StatusUnauthorized,
				response.APIError{Code: "missing_access_token", Message: "missing access token"},
				requestID,
			)
			return
		}
		if middleware.verifier == nil {
			response.WriteError(
				w,
				http.StatusUnauthorized,
				response.APIError{Code: "invalid_access_token", Message: "invalid access token"},
				requestID,
			)
			return
		}
		claims, err := middleware.verifier.VerifyAccess(r.Context(), token)
		if err != nil {
			var appErr *apperror.Error
			if errors.As(err, &appErr) && appErr.Kind == apperror.Unavailable {
				LoggerFrom(r.Context()).Error(
					"access token verification unavailable",
					zap.String("stage", "verify_access"),
					zap.Error(err),
				)
				response.WriteAppError(w, err, requestID)
				return
			}
			response.WriteError(
				w,
				http.StatusUnauthorized,
				response.APIError{Code: "invalid_access_token", Message: "invalid access token"},
				requestID,
			)
			return
		}
		ctx := context.WithValue(r.Context(), subjectIDContextKey{}, claims.SubjectID.UUID())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func accessToken(r *http.Request) string {
	isMobile := strings.EqualFold(strings.TrimSpace(r.Header.Get(HeaderAuthMode)), AuthModeMobile)
	if isMobile {
		if token := StripBearer(r.Header.Get(HeaderAccessToken)); token != "" {
			return token
		}
	} else if cookie, err := r.Cookie(CookieAccessToken); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(authorization), "bearer ") {
		if isMobile {
			return authorization
		}
		return ""
	}
	return StripBearer(authorization)
}

func StripBearer(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(strings.ToLower(value), "bearer ") {
		return strings.TrimSpace(value[7:])
	}
	return value
}

func SubjectIDFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(subjectIDContextKey{}).(uuid.UUID)
	return id, ok
}
