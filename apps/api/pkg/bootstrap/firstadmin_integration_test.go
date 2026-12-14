//go:build integration

package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zchelalo/comledge/apps/api/internal/firstadmin"
)

// These tests exercise the production wiring of the initial-superadmin
// provisioner against PostgreSQL. Every test gets its own migrated schema so the
// concurrency and rollback cases never touch or truncate the shared tables.

func TestFirstAdminProvisionConcurrentBootstrap(t *testing.T) {
	pool := migratedFirstAdminSchema(t)
	provisioner := NewFirstAdminProvisioner(pool)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	type outcome struct {
		err    error
		result firstadmin.Result
	}
	results := make(chan outcome, 2)
	start := make(chan struct{})
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			result, err := provisioner.Provision(ctx, provisionInput())
			results <- outcome{err: err, result: result}
		}()
	}
	close(start)
	wait.Wait()
	close(results)

	created := 0
	for item := range results {
		if item.err != nil {
			t.Fatalf("concurrent provision: %v", item.err)
		}
		if item.result.Created {
			created++
		}
	}
	if created != 1 {
		t.Fatalf("created runs = %d, want exactly 1", created)
	}

	users := countRows(t, pool, `SELECT COUNT(*) FROM users`)
	grants := countRows(t, pool, `SELECT COUNT(*) FROM user_permissions`)
	events := countRows(t, pool, `SELECT COUNT(*) FROM audit_events`)
	if users != 1 || grants != 1 || events != 2 {
		t.Fatalf("users=%d grants=%d events=%d, want 1/1/2", users, grants, events)
	}
	nullableActors := countRows(
		t,
		pool,
		`SELECT COUNT(*) FROM audit_events
		 WHERE actor_user_id IS NULL AND metadata ->> 'origin' = 'initial_bootstrap'`,
	)
	if nullableActors != 2 {
		t.Fatalf("bootstrap events with a null actor = %d, want 2", nullableActors)
	}
}

func TestFirstAdminProvisionRollsBackWhenAuditFails(t *testing.T) {
	pool := migratedFirstAdminSchema(t)
	execScript(t, pool, `
		CREATE FUNCTION reject_grant_audit() RETURNS trigger
		LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.action = 'user.permission_set' THEN
				RAISE EXCEPTION 'rejected grant audit' USING ERRCODE = 'check_violation';
			END IF;
			RETURN NEW;
		END;
		$$;
		CREATE TRIGGER reject_grant_audit
			BEFORE INSERT ON audit_events
			FOR EACH ROW EXECUTE FUNCTION reject_grant_audit();
	`)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	provisioner := NewFirstAdminProvisioner(pool)
	result, err := provisioner.Provision(ctx, provisionInput())
	if err == nil {
		t.Fatal("expected the rejected audit event to fail provisioning")
	}
	if result.Created {
		t.Fatal("a failed audit must not report a creation")
	}

	users := countRows(t, pool, `SELECT COUNT(*) FROM users`)
	grants := countRows(t, pool, `SELECT COUNT(*) FROM user_permissions`)
	events := countRows(t, pool, `SELECT COUNT(*) FROM audit_events`)
	if users != 0 || grants != 0 || events != 0 {
		t.Fatalf("rollback left users=%d grants=%d events=%d", users, grants, events)
	}
}

func TestFirstAdminProvisionRequiresRecoveryWithOnlyDeletedUsers(t *testing.T) {
	pool := migratedFirstAdminSchema(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	deletedID := uuid.NewV7()
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash, deleted_at)
		 VALUES ($1, $2, 'test', now())`,
		deletedID,
		"deleted-only@example.test",
	); err != nil {
		t.Fatalf("seed soft-deleted user: %v", err)
	}

	provisioner := NewFirstAdminProvisioner(pool)
	_, err := provisioner.Provision(ctx, nil)
	if !errors.Is(err, firstadmin.ErrDatabaseWithoutSuperadmin) {
		t.Fatalf("err = %v, want ErrDatabaseWithoutSuperadmin", err)
	}
	if users := countRows(t, pool, `SELECT COUNT(*) FROM users`); users != 1 {
		t.Fatalf("users = %d, want the seeded deleted account only", users)
	}
	if events := countRows(t, pool, `SELECT COUNT(*) FROM audit_events`); events != 0 {
		t.Fatalf("audit events = %d, want 0", events)
	}
}

func provisionInput() *firstadmin.Input {
	return &firstadmin.Input{
		Email:     "bootstrap@example.test",
		FirstName: "Ada",
		LastName:  "Lovelace",
		Password:  "a-sufficiently-long-password",
	}
}

// migratedFirstAdminSchema creates an isolated, migrated schema and returns a
// pool bound to it. The schema is dropped when the test finishes.
func migratedFirstAdminSchema(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping first admin integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	base, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(base.Close)

	schema := fmt.Sprintf("it_firstadmin_%s", strings.ReplaceAll(uuid.NewV7().String(), "-", ""))
	if _, err = base.Exec(ctx, `CREATE SCHEMA `+pgx.Identifier{schema}.Sanitize()); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()
		_, _ = base.Exec(cleanupCtx, `DROP SCHEMA `+pgx.Identifier{schema}.Sanitize()+` CASCADE`)
	})

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	config.MaxConns = 4
	// The isolated schema comes first so migrations create their objects there;
	// public stays reachable for the shared pg_trgm extension and its operators.
	config.ConnConfig.RuntimeParams["search_path"] = schema + ", public"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to test schema: %v", err)
	}
	t.Cleanup(pool.Close)

	applyMigrations(t, pool)
	return pool
}

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	directory := migrationsDirectory(t)
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatalf("read migrations: %v", err)
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	for _, file := range files {
		script, readErr := os.ReadFile(filepath.Join(directory, file))
		if readErr != nil {
			t.Fatalf("read migration %s: %v", file, readErr)
		}
		execScript(t, pool, string(script))
	}
}

func migrationsDirectory(t *testing.T) string {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve working directory: %v", err)
	}
	directory := filepath.Join(workingDirectory, "..", "..", "internal", "db", "migrations")
	if _, statErr := os.Stat(directory); statErr != nil {
		t.Fatalf("migrations directory not found at %s: %v", directory, statErr)
	}
	return directory
}

// execScript runs a multi-statement script through the simple protocol, which is
// what the migration files expect.
func execScript(t *testing.T, pool *pgxpool.Pool, script string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	connection, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	defer connection.Release()
	if _, err = connection.Conn().PgConn().Exec(ctx, script).ReadAll(); err != nil {
		t.Fatalf("execute script: %v", err)
	}
}

func countRows(t *testing.T, pool *pgxpool.Pool, query string) int64 {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var count int64
	if err := pool.QueryRow(ctx, query).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return count
}
