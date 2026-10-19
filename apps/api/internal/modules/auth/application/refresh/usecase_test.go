package refresh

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

type refreshRecorder struct{ calls []string }

func (recorder *refreshRecorder) add(call string) {
	recorder.calls = append(recorder.calls, call)
}

type refreshAccountStore struct {
	ports.RefreshAccountStore
	recorder *refreshRecorder
	account  domain.Account
	err      error
}

func (store refreshAccountStore) ByIDForUpdate(
	context.Context,
	domain.AccountID,
) (domain.Account, error) {
	store.recorder.add("account.lock")
	return store.account, store.err
}

type refreshTokenStore struct {
	ports.RefreshTokenStore
	recorder  *refreshRecorder
	token     domain.RefreshToken
	locked    domain.RefreshToken
	hasLocked bool
	updateErr error
}

func (store *refreshTokenStore) ByHash(context.Context, domain.TokenHash) (domain.RefreshToken, error) {
	store.recorder.add("token.identify")
	return store.token, nil
}

func (store *refreshTokenStore) ByHashForUpdate(
	context.Context,
	domain.TokenHash,
) (domain.RefreshToken, error) {
	store.recorder.add("token.lock")
	if store.hasLocked {
		return store.locked, nil
	}
	return store.token, nil
}

func (store *refreshTokenStore) Update(context.Context, domain.RefreshToken) error {
	store.recorder.add("token.update")
	return store.updateErr
}

func (store *refreshTokenStore) Create(context.Context, domain.RefreshToken) error {
	store.recorder.add("token.create")
	return nil
}

type refreshIssuer struct{ recorder *refreshRecorder }

func (issuer refreshIssuer) IssueAccess(context.Context, domain.AccountID, int64) (string, error) {
	issuer.recorder.add("access.issue")
	return "access-token", nil
}

func (issuer refreshIssuer) IssueRefresh(context.Context, domain.AccountID) (string, error) {
	issuer.recorder.add("refresh.issue")
	return "refresh-token", nil
}

type refreshIDs struct{}

func (refreshIDs) NewUUID() uuid.UUID { return uuid.MustParse("00000000-0000-7000-8000-000000000003") }

type refreshClock struct{ now time.Time }

func (clock refreshClock) Now() time.Time { return clock.now }

type refreshTransactions struct{}

func (refreshTransactions) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

func refreshFixtures(t *testing.T) (domain.AccountID, domain.Account, domain.RefreshToken) {
	t.Helper()
	accountID, err := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	if err != nil {
		t.Fatal(err)
	}
	email, err := domain.NewEmail("user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	passwordHash, err := domain.NewPasswordHash("stored-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	account := domain.NewAccount(accountID, email, passwordHash, time.Unix(0, 0).UTC())
	tokenID, err := domain.NewRefreshTokenID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	if err != nil {
		t.Fatal(err)
	}
	tokenHash, err := domain.NewTokenHash("stored-token-hash")
	if err != nil {
		t.Fatal(err)
	}
	token := domain.RehydrateRefreshToken(
		tokenID,
		accountID,
		tokenHash,
		time.Unix(2_000_000_000, 0).UTC(),
		nil,
		time.Unix(1_700_000_000, 0).UTC(),
	)
	return accountID, account, token
}

func TestExecuteLocksAccountBeforeRefreshToken(t *testing.T) {
	recorder := &refreshRecorder{}
	_, account, token := refreshFixtures(t)
	tokens := &refreshTokenStore{recorder: recorder, token: token}
	useCase := New(
		refreshAccountStore{recorder: recorder, account: account},
		refreshIssuer{recorder: recorder},
		tokens,
		refreshIDs{},
		refreshClock{time.Unix(1_750_000_000, 0).UTC()},
		refreshTransactions{},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{RefreshToken: "raw-refresh-token"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"token.identify",
		"account.lock",
		"token.lock",
		"access.issue",
		"refresh.issue",
		"token.update",
		"token.create",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteRejectsTokenRevokedBeforeLock(t *testing.T) {
	recorder := &refreshRecorder{}
	_, account, token := refreshFixtures(t)
	revokedAt := time.Unix(1_749_000_000, 0).UTC()
	token.Revoke(revokedAt)
	tokens := &refreshTokenStore{recorder: recorder, token: token, locked: token, hasLocked: true}
	useCase := New(
		refreshAccountStore{recorder: recorder, account: account},
		refreshIssuer{recorder: recorder},
		tokens,
		refreshIDs{},
		refreshClock{time.Unix(1_750_000_000, 0).UTC()},
		refreshTransactions{},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{RefreshToken: "raw-refresh-token"})
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	want := []string{"token.identify"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteRejectsDeletedAccount(t *testing.T) {
	recorder := &refreshRecorder{}
	_, account, token := refreshFixtures(t)
	account.SoftDelete(time.Unix(1_749_000_000, 0).UTC())
	tokens := &refreshTokenStore{recorder: recorder, token: token}
	useCase := New(
		refreshAccountStore{recorder: recorder, account: account},
		refreshIssuer{recorder: recorder},
		tokens,
		refreshIDs{},
		refreshClock{time.Unix(1_750_000_000, 0).UTC()},
		refreshTransactions{},
		time.Hour,
	)

	_, err := useCase.Execute(context.Background(), Command{RefreshToken: "raw-refresh-token"})
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	want := []string{"token.identify", "account.lock"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}
