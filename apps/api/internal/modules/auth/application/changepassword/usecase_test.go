package changepassword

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

type changeRecorder struct{ calls []string }

func (recorder *changeRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

type passwordStore struct {
	ports.PasswordStore
	recorder  *changeRecorder
	account   domain.Account
	loadErr   error
	updateErr error
}

func (store passwordStore) ByIDForUpdate(context.Context, domain.AccountID) (domain.Account, error) {
	store.recorder.add("credentials.lock")
	return store.account, store.loadErr
}

func (store passwordStore) UpdatePassword(
	context.Context,
	domain.AccountID,
	string,
	time.Time,
) error {
	store.recorder.add("password.update")
	return store.updateErr
}

type sessionRevoker struct {
	ports.SessionRevoker
	recorder *changeRecorder
	err      error
}

func (revoker sessionRevoker) RevokeAllForUser(context.Context, uuid.UUID, time.Time) error {
	revoker.recorder.add("sessions.revoke")
	return revoker.err
}

type auditAppender struct {
	recorder *changeRecorder
}

func (appender auditAppender) Append(context.Context, ports.AuditEvent) error {
	appender.recorder.add("audit.append")
	return nil
}

type changeHasher struct {
	recorder   *changeRecorder
	compareErr error
}

func (changeHasher) Hash(context.Context, string) (string, error) { return "new-hash", nil }

func (hasher changeHasher) Compare(context.Context, string, string) error {
	hasher.recorder.add("password.compare")
	return hasher.compareErr
}

type changeTransactions struct{}

func (changeTransactions) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

type changeClock struct{}

func (changeClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func activeTestAccount(t *testing.T) (domain.AccountID, domain.Account) {
	t.Helper()
	accountID, err := domain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	if err != nil {
		t.Fatal(err)
	}
	email, err := domain.NewEmail("user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	hash, err := domain.NewPasswordHash("stored-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	return accountID, domain.NewAccount(accountID, email, hash, time.Unix(0, 0).UTC())
}

func newUseCase(recorder *changeRecorder, store passwordStore, revoker sessionRevoker, hasher changeHasher) *UseCase {
	return New(store, revoker, auditAppender{recorder: recorder}, changeTransactions{}, hasher, changeClock{})
}

func TestExecuteRejectsInvalidNewPassword(t *testing.T) {
	recorder := &changeRecorder{}
	accountID, account := activeTestAccount(t)
	useCase := newUseCase(
		recorder,
		passwordStore{recorder: recorder, account: account},
		sessionRevoker{recorder: recorder},
		changeHasher{recorder: recorder},
	)

	err := useCase.Execute(
		context.Background(),
		Command{AccountID: accountID.UUID(), CurrentPassword: "old-password", NewPassword: "short"},
	)
	if !errors.Is(err, ErrInvalidNewPassword) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidNewPassword)
	}
	if len(recorder.calls) != 0 {
		t.Fatalf("calls = %v, want none", recorder.calls)
	}
}

func TestExecuteRejectsUnchangedPassword(t *testing.T) {
	recorder := &changeRecorder{}
	accountID, account := activeTestAccount(t)
	useCase := newUseCase(
		recorder,
		passwordStore{recorder: recorder, account: account},
		sessionRevoker{recorder: recorder},
		changeHasher{recorder: recorder},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			AccountID:       accountID.UUID(),
			CurrentPassword: "a-long-enough-password",
			NewPassword:     "a-long-enough-password",
		},
	)
	if !errors.Is(err, ErrPasswordUnchanged) {
		t.Fatalf("error = %v, want %v", err, ErrPasswordUnchanged)
	}
	if len(recorder.calls) != 0 {
		t.Fatalf("calls = %v, want none", recorder.calls)
	}
}

func TestExecuteRejectsWrongCurrentPasswordWithoutMutations(t *testing.T) {
	recorder := &changeRecorder{}
	accountID, account := activeTestAccount(t)
	useCase := newUseCase(
		recorder,
		passwordStore{recorder: recorder, account: account},
		sessionRevoker{recorder: recorder},
		changeHasher{recorder: recorder, compareErr: errors.New("mismatch")},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			AccountID:       accountID.UUID(),
			CurrentPassword: "wrong-password",
			NewPassword:     "a-brand-new-password",
		},
	)
	if !errors.Is(err, ErrInvalidCurrentPassword) {
		t.Fatalf("error = %v, want %v", err, ErrInvalidCurrentPassword)
	}
	want := []string{"credentials.lock", "password.compare"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteUpdatesRevokesAndAudits(t *testing.T) {
	recorder := &changeRecorder{}
	accountID, account := activeTestAccount(t)
	useCase := newUseCase(
		recorder,
		passwordStore{recorder: recorder, account: account},
		sessionRevoker{recorder: recorder},
		changeHasher{recorder: recorder},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			AccountID:       accountID.UUID(),
			CurrentPassword: "old-password",
			NewPassword:     "a-brand-new-password",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"credentials.lock",
		"password.compare",
		"password.update",
		"sessions.revoke",
		"audit.append",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteDoesNotAuditWhenRevocationFails(t *testing.T) {
	recorder := &changeRecorder{}
	accountID, account := activeTestAccount(t)
	revokeErr := errors.New("sessions unavailable")
	useCase := newUseCase(
		recorder,
		passwordStore{recorder: recorder, account: account},
		sessionRevoker{recorder: recorder, err: revokeErr},
		changeHasher{recorder: recorder},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			AccountID:       accountID.UUID(),
			CurrentPassword: "old-password",
			NewPassword:     "a-brand-new-password",
		},
	)
	if !errors.Is(err, revokeErr) {
		t.Fatalf("error = %v, want %v", err, revokeErr)
	}
	want := []string{"credentials.lock", "password.compare", "password.update", "sessions.revoke"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}
