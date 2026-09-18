package login

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
)

type loginRecorder struct{ calls []string }

func (recorder *loginRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

type credentialStore struct {
	ports.CredentialStore
	recorder *loginRecorder
	account  domain.Account
	err      error
}

func (store credentialStore) ByEmail(context.Context, domain.Email) (domain.Account, error) {
	store.recorder.add("credentials.load")
	return store.account, store.err
}

type passwordHasher struct {
	recorder *loginRecorder
	err      error
}

func (passwordHasher) Hash(context.Context, string) (string, error) { return "", nil }
func (hasher passwordHasher) Compare(context.Context, string, string) error {
	hasher.recorder.add("password.compare")
	return hasher.err
}

type tokenIssuer struct{ recorder *loginRecorder }

func (issuer tokenIssuer) IssueAccess(context.Context, domain.AccountID) (string, error) {
	issuer.recorder.add("access.issue")
	return "access-token", nil
}

func (issuer tokenIssuer) IssueRefresh(context.Context, domain.AccountID) (string, error) {
	issuer.recorder.add("refresh.issue")
	return "refresh-token", nil
}

type refreshStore struct {
	ports.RefreshTokenStore
	recorder *loginRecorder
	stored   domain.RefreshToken
}

func (store *refreshStore) Create(_ context.Context, token domain.RefreshToken) error {
	store.recorder.add("refresh.create")
	store.stored = token
	return nil
}

type loginIDs struct{ value uuid.UUID }

func (ids loginIDs) NewUUID() uuid.UUID { return ids.value }

type loginClock struct{ now time.Time }

func (clock loginClock) Now() time.Time { return clock.now }

func TestExecuteIssuesTokensAndStoresRefreshToken(t *testing.T) {
	recorder := &loginRecorder{}
	accountID, _ := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	refreshID := uuid.MustParse("00000000-0000-7000-8000-000000000002")
	email, _ := domain.NewEmail("user@example.com")
	hash, _ := domain.NewPasswordHash("stored-password-hash")
	now := time.Unix(1_700_000_000, 0).UTC()
	account := domain.NewAccount(accountID, email, hash, now)
	refreshes := &refreshStore{recorder: recorder}
	useCase := New(
		credentialStore{recorder: recorder, account: account},
		passwordHasher{recorder: recorder},
		tokenIssuer{recorder},
		refreshes,
		loginIDs{refreshID},
		loginClock{now},
		24*time.Hour,
	)

	result, err := useCase.Execute(context.Background(), Command{Email: email.String(), Password: "password"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"credentials.load", "password.compare", "access.issue", "refresh.issue", "refresh.create"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if result.AccountID != accountID || result.AccessToken != "access-token" || result.RefreshToken != "refresh-token" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if refreshes.stored.AccountID() != accountID || !refreshes.stored.ExpiresAt().Equal(now.Add(24*time.Hour)) {
		t.Fatalf("unexpected stored refresh token")
	}
}

func TestExecuteHidesUnknownAccountAsInvalidCredentials(t *testing.T) {
	recorder := &loginRecorder{}
	useCase := New(
		credentialStore{recorder: recorder, err: ports.ErrAccountNotFound},
		passwordHasher{recorder: recorder},
		tokenIssuer{recorder},
		&refreshStore{recorder: recorder},
		loginIDs{uuid.NewV7()},
		loginClock{time.Now()},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{Email: "missing@example.com", Password: "password"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
	}
	if !reflect.DeepEqual(recorder.calls, []string{"credentials.load"}) {
		t.Fatalf("calls = %v", recorder.calls)
	}
}

func TestExecuteHidesWrongPasswordAsInvalidCredentials(t *testing.T) {
	recorder := &loginRecorder{}
	accountID, _ := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	email, _ := domain.NewEmail("user@example.com")
	hash, _ := domain.NewPasswordHash("stored-password-hash")
	account := domain.NewAccount(accountID, email, hash, time.Unix(0, 0).UTC())
	useCase := New(
		credentialStore{recorder: recorder, account: account},
		passwordHasher{recorder: recorder, err: errors.New("password mismatch")},
		tokenIssuer{recorder},
		&refreshStore{recorder: recorder},
		loginIDs{uuid.NewV7()},
		loginClock{time.Now()},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{Email: email.String(), Password: "wrong-password"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
	}
	want := []string{"credentials.load", "password.compare"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteHidesDeletedAccountAsInvalidCredentials(t *testing.T) {
	recorder := &loginRecorder{}
	accountID, _ := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	email, _ := domain.NewEmail("user@example.com")
	hash, _ := domain.NewPasswordHash("stored-password-hash")
	account := domain.NewAccount(accountID, email, hash, time.Unix(0, 0).UTC())
	account.SoftDelete(time.Unix(1, 0).UTC())
	useCase := New(
		credentialStore{recorder: recorder, account: account},
		passwordHasher{recorder: recorder},
		tokenIssuer{recorder},
		&refreshStore{recorder: recorder},
		loginIDs{uuid.NewV7()},
		loginClock{time.Now()},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{Email: email.String(), Password: "password"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCredentials)
	}
	if !reflect.DeepEqual(recorder.calls, []string{"credentials.load"}) {
		t.Fatalf("calls = %v", recorder.calls)
	}
}
