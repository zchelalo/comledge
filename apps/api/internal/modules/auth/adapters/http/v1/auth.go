package v1

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/changepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/login"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/logout"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/refresh"
	"github.com/zchelalo/comledge/apps/api/pkg/response"
)

const (
	cookieAccessToken  = "access_token"
	cookieRefreshToken = "refresh_token"
	accessCookiePath   = "/api"
	refreshCookiePath  = "/api/v1/auth"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type tokenResponse struct {
	AccountID    string `json:"account_id"`
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (handler *Handler) Login(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.RequestIDFrom(r.Context())
	var body loginRequest
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		writeInvalidJSON(w, requestID)
		return
	}
	result, err := handler.loginUC.Execute(r.Context(), login.Command{Email: body.Email, Password: body.Password})
	if err != nil {
		response.WriteAppError(w, err, requestID)
		return
	}
	handler.writeTokens(w, r, http.StatusOK, result.AccountID.String(), result.AccessToken, result.RefreshToken)
}

func (handler *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.RequestIDFrom(r.Context())
	token, ok := refreshToken(w, r, requestID)
	if !ok {
		return
	}
	result, err := handler.refreshUC.Execute(r.Context(), refresh.Command{RefreshToken: token})
	if err != nil {
		response.WriteAppError(w, err, requestID)
		return
	}
	handler.writeTokens(w, r, http.StatusOK, result.AccountID.String(), result.AccessToken, result.RefreshToken)
}

func (handler *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.RequestIDFrom(r.Context())
	accountID, ok := middleware.SubjectIDFrom(r.Context())
	if !ok {
		response.WriteError(
			w,
			http.StatusUnauthorized,
			response.APIError{Code: "unauthorized", Message: "subject id not found in context"},
			requestID,
		)
		return
	}
	var body changePasswordRequest
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		writeInvalidJSON(w, requestID)
		return
	}
	err := handler.changePasswordUC.Execute(
		r.Context(),
		changepassword.Command{
			AccountID:       accountID,
			CurrentPassword: body.CurrentPassword,
			NewPassword:     body.NewPassword,
		},
	)
	if err != nil {
		response.WriteAppError(w, err, requestID)
		return
	}
	handler.clearSessionCookies(w)
	w.WriteHeader(http.StatusNoContent)
}

func (handler *Handler) clearSessionCookies(w http.ResponseWriter) {
	expired := time.Unix(1, 0)
	handler.setCookie(w, cookieAccessToken, "", accessCookiePath, expired, -1)
	handler.setCookie(w, cookieRefreshToken, "", refreshCookiePath, expired, -1)
}

func (handler *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.RequestIDFrom(r.Context())
	token, ok := refreshToken(w, r, requestID)
	if !ok {
		return
	}
	if err := handler.logoutUC.Execute(r.Context(), logout.Command{RefreshToken: token}); err != nil {
		response.WriteAppError(w, err, requestID)
		return
	}
	if !mobile(r) {
		handler.clearSessionCookies(w)
	}
	response.WriteJSON(w, http.StatusOK, map[string]string{"message": "successfully logged out"}, nil, requestID)
}

func (handler *Handler) writeTokens(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	accountID, access, refresh string,
) {
	result := tokenResponse{AccountID: accountID}
	if mobile(r) {
		result.AccessToken, result.RefreshToken = access, refresh
	} else {
		now := time.Now().UTC()
		handler.setCookie(w, cookieAccessToken, access, accessCookiePath, now.Add(handler.accessTTL), 0)
		handler.setCookie(w, cookieRefreshToken, refresh, refreshCookiePath, now.Add(handler.refreshTTL), 0)
	}
	response.WriteJSON(w, status, result, nil, middleware.RequestIDFrom(r.Context()))
}

func (handler *Handler) setCookie(w http.ResponseWriter, name, value, path string, expires time.Time, maxAge int) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     name,
			Value:    value,
			Path:     path,
			HttpOnly: true,
			Secure:   handler.secureCookies,
			SameSite: http.SameSiteLaxMode,
			Expires:  expires,
			MaxAge:   maxAge,
		},
	)
}

func refreshToken(w http.ResponseWriter, r *http.Request, requestID string) (string, bool) {
	if mobile(r) {
		var body tokenRequest
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			writeInvalidJSON(w, requestID)
			return "", false
		}
		return middleware.StripBearer(body.RefreshToken), true
	}
	cookie, err := r.Cookie(cookieRefreshToken)
	if err != nil {
		response.WriteError(
			w,
			http.StatusUnauthorized,
			response.APIError{Code: "missing_refresh_token", Message: "refresh token is required"},
			requestID,
		)
		return "", false
	}
	return strings.TrimSpace(cookie.Value), true
}

func mobile(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get(middleware.HeaderAuthMode)), middleware.AuthModeMobile)
}

func writeInvalidJSON(w http.ResponseWriter, requestID string) {
	response.WriteError(
		w,
		http.StatusBadRequest,
		response.APIError{Code: "invalid_json", Message: "invalid json body"},
		requestID,
	)
}
