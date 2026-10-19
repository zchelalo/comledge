package v1

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/changepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/login"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/logout"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/refresh"
)

type Handler struct {
	loginUC          *login.UseCase
	refreshUC        *refresh.UseCase
	logoutUC         *logout.UseCase
	changePasswordUC *changepassword.UseCase
	secureCookies    bool
	accessTTL        time.Duration
	refreshTTL       time.Duration
}

func NewHandler(
	loginUC *login.UseCase,
	refreshUC *refresh.UseCase,
	logoutUC *logout.UseCase,
	changePasswordUC *changepassword.UseCase,
	secureCookies bool,
	accessTTL, refreshTTL time.Duration,
) *Handler {
	return &Handler{
		loginUC:          loginUC,
		refreshUC:        refreshUC,
		logoutUC:         logoutUC,
		changePasswordUC: changePasswordUC,
		secureCookies:    secureCookies,
		accessTTL:        accessTTL,
		refreshTTL:       refreshTTL,
	}
}
