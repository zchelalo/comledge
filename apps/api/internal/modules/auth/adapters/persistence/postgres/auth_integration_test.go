//go:build integration

package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/changepassword"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/login"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/refresh"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/application/verifyaccess"
	authdomain "github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
)

const (
	oldPassword = "old-password-123"
	newPassword = "new-password-456"
)

// This test runs only against a disposable, already migrated PostgreSQL database
// provided through COMLEDGE_TEST_DATABASE_URL, like the other integration tests
// in the repository. It drives the real repositories and transactions to prove
// that changing a password invalidates previously issued access and refresh
// tokens through the stored credential version.
func TestPasswordChangeInvalidatesIssuedTokens(t *testing.T) {
	pool := authTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	credentials := NewCredentialRepository(pool)
	refreshes := NewRefreshTokenRepository(pool)
	transactions := txpostgres.NewPostgresManager(pool)
	hasher := password.NewBcryptHasher(4)
	tokens := newTokenStub()
	accountID := seedUser(t, ctx, pool, hasher, oldPassword)

	loginUC := login.New(credentials, hasher, tokens, refreshes, idgen.UUIDGenerator{}, realClock{}, transactions, time.Hour)
	refreshUC := refresh.New(credentials, tokens, refreshes, idgen.UUIDGenerator{}, realClock{}, transactions, time.Hour)
	changeUC := changepassword.New(credentials, refreshes, auditStub{}, transactions, hasher, realClock{})
	verifier := verifyaccess.New(tokens, credentials)

	first, err := loginUC.Execute(ctx, login.Command{Email: emailFor(accountID), Password: oldPassword})
	if err != nil {
		t.Fatalf("initial login failed: %v", err)
	}
	if _, err := verifier.VerifyAccess(ctx, first.AccessToken); err != nil {
		t.Fatalf("fresh access token should be accepted: %v", err)
	}

	if err := changeUC.Execute(
		ctx,
		changepassword.Command{AccountID: accountID, CurrentPassword: oldPassword, NewPassword: newPassword},
	); err != nil {
		t.Fatalf("password change failed: %v", err)
	}

	if _, err := verifier.VerifyAccess(ctx, first.AccessToken); !errors.Is(err, ports.ErrAccountNotFound) {
		t.Fatalf("stale access token error = %v, want %v", err, ports.ErrAccountNotFound)
	}
	if _, err := refreshUC.Execute(ctx, refresh.Command{RefreshToken: first.RefreshToken}); !errors.Is(err, refresh.ErrInvalidRefreshToken) {
		t.Fatalf("stale refresh token error = %v, want %v", err, refresh.ErrInvalidRefreshToken)
	}
	if _, err := loginUC.Execute(ctx, login.Command{Email: emailFor(accountID), Password: oldPassword}); !errors.Is(err, login.ErrInvalidCredentials) {
		t.Fatalf("old password login error = %v, want %v", err, login.ErrInvalidCredentials)
	}

	second, err := loginUC.Execute(ctx, login.Command{Email: emailFor(accountID), Password: newPassword})
	if err != nil {
		t.Fatalf("login with the new password failed: %v", err)
	}
	if _, err := verifier.VerifyAccess(ctx, second.AccessToken); err != nil {
		t.Fatalf("access token issued after the change should be accepted: %v", err)
	}
}

// A login racing with the password change must never leave a usable refresh
// token behind: either the login sees the stale credential and is rejected, or
// the change revokes the token it just created.
func TestConcurrentLoginCannotOutlivePasswordChange(t *testing.T) {
	pool := authTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	credentials := NewCredentialRepository(pool)
	refreshes := NewRefreshTokenRepository(pool)
	transactions := txpostgres.NewPostgresManager(pool)
	hasher := password.NewBcryptHasher(4)
	tokens := newTokenStub()
	accountID := seedUser(t, ctx, pool, hasher, oldPassword)

	loginUC := login.New(credentials, hasher, tokens, refreshes, idgen.UUIDGenerator{}, realClock{}, transactions, time.Hour)
	refreshUC := refresh.New(credentials, tokens, refreshes, idgen.UUIDGenerator{}, realClock{}, transactions, time.Hour)
	changeUC := changepassword.New(credentials, refreshes, auditStub{}, transactions, hasher, realClock{})

	var (
		wait      sync.WaitGroup
		loginOut  login.Result
		loginErr  error
		changeErr error
	)
	wait.Add(2)
	go func() {
		defer wait.Done()
		loginOut, loginErr = loginUC.Execute(ctx, login.Command{Email: emailFor(accountID), Password: oldPassword})
	}()
	go func() {
		defer wait.Done()
		changeErr = changeUC.Execute(
			ctx,
			changepassword.Command{AccountID: accountID, CurrentPassword: oldPassword, NewPassword: newPassword},
		)
	}()
	wait.Wait()

	if changeErr != nil {
		t.Fatalf("password change failed: %v", changeErr)
	}
	switch {
	case errors.Is(loginErr, login.ErrInvalidCredentials):
		return
	case loginErr != nil:
		t.Fatalf("unexpected login error: %v", loginErr)
	}
	if _, err := refreshUC.Execute(ctx, refresh.Command{RefreshToken: loginOut.RefreshToken}); !errors.Is(err, refresh.ErrInvalidRefreshToken) {
		t.Fatalf("concurrent login left a usable refresh token: err = %v", err)
	}
}

type tokenStub struct {
	mu     sync.Mutex
	claims map[string]ports.AccessClaims
}

func newTokenStub() *tokenStub {
	return &tokenStub{claims: map[string]ports.AccessClaims{}}
}

func (stub *tokenStub) IssueAccess(
	_ context.Context,
	accountID authdomain.AccountID,
	credentialVersion int64,
) (string, error) {
	token := "access-" + uuid.NewV7().String()
	stub.mu.Lock()
	stub.claims[token] = ports.AccessClaims{SubjectID: accountID, CredentialVersion: credentialVersion}
	stub.mu.Unlock()
	return token, nil
}

func (stub *tokenStub) IssueRefresh(context.Context, authdomain.AccountID) (string, error) {
	return "refresh-" + uuid.NewV7().String(), nil
}

func (stub *tokenStub) VerifyAccess(_ context.Context, raw string) (ports.AccessClaims, error) {
	stub.mu.Lock()
	defer stub.mu.Unlock()
	claims, ok := stub.claims[raw]
	if !ok {
		return ports.AccessClaims{}, errors.New("unknown access token")
	}
	return claims, nil
}

type auditStub struct{}

func (auditStub) Append(context.Context, ports.AuditEvent) error { return nil }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

func authTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping auth persistence integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	config.MaxConns = 8
	config.MinConns = 0
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}
	var probe int
	if err := pool.QueryRow(ctx, `SELECT 1 FROM users LIMIT 1`).Scan(&probe); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("test database is not migrated: %v", err)
	}
	return pool
}

func seedUser(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	hasher password.Hasher,
	plainText string,
) uuid.UUID {
	t.Helper()
	accountID := uuid.NewV7()
	hash, err := hasher.Hash(ctx, plainText)
	if err != nil {
		t.Fatalf("hash seed password: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash, created_at, updated_at)
		 VALUES ($1, $2, $3, now(), now())`,
		accountID,
		emailFor(accountID),
		hash,
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM refresh_tokens WHERE user_id = $1`, accountID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, accountID)
	})
	return accountID
}

func emailFor(accountID uuid.UUID) string {
	return fmt.Sprintf("auth-it-%s@example.com", accountID)
}
