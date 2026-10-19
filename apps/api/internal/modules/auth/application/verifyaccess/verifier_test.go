package verifyaccess

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	authdomain "github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type tokenStub struct {
	claims ports.AccessClaims
	err    error
}

func (stub tokenStub) VerifyAccess(context.Context, string) (ports.AccessClaims, error) {
	return stub.claims, stub.err
}

type credentialStub struct {
	account authdomain.Account
	err     error
}

func (stub credentialStub) CreateAccount(context.Context, authdomain.Account) error {
	return nil
}

func (stub credentialStub) ByEmail(context.Context, authdomain.Email) (authdomain.Account, error) {
	return authdomain.Account{}, ports.ErrAccountNotFound
}

func (stub credentialStub) ByID(context.Context, authdomain.AccountID) (authdomain.Account, error) {
	return stub.account, stub.err
}

func TestVerifyAccessAcceptsActiveAccount(t *testing.T) {
	account := activeAccount(t)
	verifier := New(tokenStub{claims: claimsFor(account.ID())}, credentialStub{account: account})

	claims, err := verifier.VerifyAccess(context.Background(), "token")
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectID != account.ID() {
		t.Fatalf("subject = %v, want %v", claims.SubjectID, account.ID())
	}
}

func TestVerifyAccessRejectsDeletedAccount(t *testing.T) {
	account := activeAccount(t)
	account.SoftDelete(time.Now())
	verifier := New(tokenStub{claims: claimsFor(account.ID())}, credentialStub{account: account})

	_, err := verifier.VerifyAccess(context.Background(), "token")
	if !errors.Is(err, ports.ErrAccountNotFound) {
		t.Fatalf("error = %v, want %v", err, ports.ErrAccountNotFound)
	}
}

func TestVerifyAccessReportsPersistenceFailureAsUnavailable(t *testing.T) {
	account := activeAccount(t)
	verifier := New(
		tokenStub{claims: claimsFor(account.ID())},
		credentialStub{err: errors.New("database unavailable")},
	)

	_, err := verifier.VerifyAccess(context.Background(), "token")
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || appErr.Kind != apperror.Unavailable {
		t.Fatalf("error = %v, want unavailable app error", err)
	}
}

func TestVerifyAccessRejectsStaleCredentialVersion(t *testing.T) {
	account := activeAccountWithVersion(t, 2)
	verifier := New(
		tokenStub{claims: ports.AccessClaims{SubjectID: account.ID(), CredentialVersion: 1}},
		credentialStub{account: account},
	)

	_, err := verifier.VerifyAccess(context.Background(), "token")
	if !errors.Is(err, ports.ErrAccountNotFound) {
		t.Fatalf("error = %v, want %v", err, ports.ErrAccountNotFound)
	}
}

func TestVerifyAccessAcceptsCurrentCredentialVersion(t *testing.T) {
	account := activeAccountWithVersion(t, 2)
	verifier := New(
		tokenStub{claims: ports.AccessClaims{SubjectID: account.ID(), CredentialVersion: 2}},
		credentialStub{account: account},
	)

	if _, err := verifier.VerifyAccess(context.Background(), "token"); err != nil {
		t.Fatal(err)
	}
}

func activeAccount(t *testing.T) authdomain.Account {
	t.Helper()
	id, err := authdomain.NewAccountID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	if err != nil {
		t.Fatal(err)
	}
	email, err := authdomain.NewEmail("user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	hash, err := authdomain.NewPasswordHash("stored-password-hash")
	if err != nil {
		t.Fatal(err)
	}
	return authdomain.NewAccount(id, email, hash, time.Unix(1_700_000_000, 0).UTC())
}

func activeAccountWithVersion(t *testing.T, version int64) authdomain.Account {
	t.Helper()
	base := activeAccount(t)
	return authdomain.RehydrateAccount(
		base.ID(),
		base.Email(),
		base.PasswordHash(),
		version,
		base.CreatedAt(),
		base.UpdatedAt(),
		base.DeletedAt(),
	)
}

func claimsFor(id authdomain.AccountID) ports.AccessClaims {
	return ports.AccessClaims{SubjectID: id}
}
