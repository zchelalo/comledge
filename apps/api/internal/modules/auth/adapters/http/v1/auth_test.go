package v1

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/changepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"go.uber.org/zap"
)

var errPasswordMismatch = errors.New("password mismatch")

type accessVerifier struct{ accountID domain.AccountID }

func (verifier accessVerifier) VerifyAccess(context.Context, string) (ports.AccessClaims, error) {
	return ports.AccessClaims{SubjectID: verifier.accountID}, nil
}

type passwordStoreFake struct {
	account domain.Account
}

func (store passwordStoreFake) ByIDForUpdate(context.Context, domain.AccountID) (domain.Account, error) {
	return store.account, nil
}

func (passwordStoreFake) UpdatePassword(context.Context, domain.AccountID, string, time.Time) error {
	return nil
}

type sessionRevokerFake struct{}

func (sessionRevokerFake) RevokeAllForUser(context.Context, uuid.UUID, time.Time) error {
	return nil
}

type auditAppenderFake struct{}

func (auditAppenderFake) Append(context.Context, ports.AuditEvent) error { return nil }

type hasherFake struct{ compareErr error }

func (hasherFake) Hash(context.Context, string) (string, error) { return "new-hash", nil }

func (hasher hasherFake) Compare(context.Context, string, string) error { return hasher.compareErr }

type transactionsFake struct{}

func (transactionsFake) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

type clockFake struct{}

func (clockFake) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func postChangePassword(accountID domain.AccountID, compareErr error) *http.Response {
	useCase := changepassword.New(
		passwordStoreFake{account: accountForTest(accountID)},
		sessionRevokerFake{},
		auditAppenderFake{},
		transactionsFake{},
		hasherFake{compareErr: compareErr},
		clockFake{},
	)
	handler := NewHandler(nil, nil, nil, useCase, false, time.Hour, time.Hour)
	mux := http.NewServeMux()
	NewRouter(handler, middleware.New(zap.NewNop(), "", accessVerifier{accountID: accountID})).Register(mux)
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/change-password",
		strings.NewReader(`{"current_password":"old","new_password":"a-brand-new-password"}`),
	)
	request.Header.Set(middleware.HeaderAuthMode, middleware.AuthModeMobile)
	request.Header.Set(middleware.HeaderAccessToken, "token")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	return recorder.Result()
}

func accountForTest(accountID domain.AccountID) domain.Account {
	email, _ := domain.NewEmail("user@example.com")
	hash, _ := domain.NewPasswordHash("stored-password-hash")
	return domain.NewAccount(accountID, email, hash, time.Unix(0, 0).UTC())
}

func TestChangePasswordClearsSessionCookies(t *testing.T) {
	accountID, _ := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	response := postChangePassword(accountID, nil)

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNoContent)
	}
	cookies := response.Cookies()
	if len(cookies) != 2 {
		t.Fatalf("cookies = %v, want access and refresh cookies cleared", cookies)
	}
	for _, cookie := range cookies {
		if cookie.MaxAge != -1 {
			t.Fatalf("cookie %q max-age = %d, want -1", cookie.Name, cookie.MaxAge)
		}
	}
}

func TestChangePasswordReturnsInvalidCurrentPassword(t *testing.T) {
	accountID, _ := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	response := postChangePassword(accountID, errPasswordMismatch)

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusBadRequest)
	}
}
