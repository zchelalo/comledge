//go:build integration

package updatesection

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
)

// This test runs only against a disposable, already migrated PostgreSQL database
// provided through COMLEDGE_TEST_DATABASE_URL. It never touches the development
// database from apps/api/.env. Run it with, for example:
//
//	COMLEDGE_TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/comledge_test?sslmode=disable \
//	  go test ./internal/modules/article/application/updatesection/ -run SerializesConcurrent -count=5
const integrationTestTimeout = 30 * time.Second

type signalingStore struct {
	ports.SectionStore
	ready chan<- struct{}
}

func (store *signalingStore) LockHierarchy(ctx context.Context) error {
	select {
	case store.ready <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	return store.SectionStore.LockHierarchy(ctx)
}

type sectionTreeSeed struct {
	actor uuid.UUID
	a     uuid.UUID
	b     uuid.UUID
	c     uuid.UUID
	d     uuid.UUID
}

func integrationSectionName(id uuid.UUID) string {
	return "Integration " + id.String()
}

func integrationSectionSlug(id uuid.UUID) string {
	return "it-" + id.String()
}

func insertIntegrationSection(
	ctx context.Context,
	pool *pgxpool.Pool,
	id uuid.UUID,
	parent *uuid.UUID,
	actor uuid.UUID,
) error {
	_, err := pool.Exec(
		ctx,
		`INSERT INTO sections
		   (id, parent_id, name, slug, description, sort_order, created_by, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, '', 1, $5, now(), now())`,
		id,
		parent,
		integrationSectionName(id),
		integrationSectionSlug(id),
		actor,
	)
	return err
}

func seedSectionTrees(t *testing.T, ctx context.Context, pool *pgxpool.Pool) sectionTreeSeed {
	t.Helper()
	seed := sectionTreeSeed{
		actor: uuid.NewV7(),
		a:     uuid.NewV7(),
		b:     uuid.NewV7(),
		c:     uuid.NewV7(),
		d:     uuid.NewV7(),
	}
	t.Cleanup(func() { seed.cleanup(t, pool) })
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash, created_at, updated_at)
		 VALUES ($1, $2, 'integration', now(), now())`,
		seed.actor,
		fmt.Sprintf("integration-%s@example.com", seed.actor),
	); err != nil {
		t.Fatalf("seed integration user: %v", err)
	}
	trees := []struct {
		id     uuid.UUID
		parent *uuid.UUID
	}{
		{id: seed.a},
		{id: seed.b, parent: &seed.a},
		{id: seed.c},
		{id: seed.d, parent: &seed.c},
	}
	for _, tree := range trees {
		if err := insertIntegrationSection(ctx, pool, tree.id, tree.parent, seed.actor); err != nil {
			t.Fatalf("seed integration section %s: %v", tree.id, err)
		}
	}
	return seed
}

func (seed sectionTreeSeed) cleanup(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(
		ctx,
		`DELETE FROM sections WHERE id IN ($1, $2, $3, $4)`,
		seed.a,
		seed.b,
		seed.c,
		seed.d,
	); err != nil {
		t.Errorf("cleanup integration sections: %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, seed.actor); err != nil {
		t.Errorf("cleanup integration user: %v", err)
	}
}

func assertNoSectionCycle(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	seed sectionTreeSeed,
) {
	t.Helper()
	rows, err := pool.Query(
		ctx,
		`SELECT id::text, parent_id::text FROM sections WHERE id IN ($1, $2, $3, $4)`,
		seed.a,
		seed.b,
		seed.c,
		seed.d,
	)
	if err != nil {
		t.Fatalf("read section parents: %v", err)
	}
	defer rows.Close()
	parents := make(map[string]string)
	for rows.Next() {
		var id string
		var parent *string
		if err := rows.Scan(&id, &parent); err != nil {
			t.Fatalf("scan section parent: %v", err)
		}
		if parent != nil {
			parents[id] = *parent
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate section parents: %v", err)
	}
	ids := []string{seed.a.String(), seed.b.String(), seed.c.String(), seed.d.String()}
	for _, id := range ids {
		seen := make(map[string]bool)
		current := id
		for range len(ids) + 1 {
			if seen[current] {
				t.Fatalf("cycle detected through section %s", current)
			}
			seen[current] = true
			next, ok := parents[current]
			if !ok {
				break
			}
			current = next
		}
	}
}

// waitForAdvisoryWaiters blocks until want backends wait on an advisory lock.
// It proves the concurrent moves are actually contending inside PostgreSQL
// before the coordinator releases the hierarchy lock, so the test cannot pass
// merely because one move finished before the other started. The wait is
// scoped to this test's connections through a unique application_name so other
// sessions on the same instance cannot satisfy the check.
func waitForAdvisoryWaiters(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	applicationName string,
	want int64,
) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var waiting int64
		if err := pool.QueryRow(
			ctx,
			`SELECT count(*)
			   FROM pg_locks AS locks
			   JOIN pg_stat_activity AS activity ON activity.pid = locks.pid
			  WHERE locks.locktype = 'advisory'
			    AND NOT locks.granted
			    AND activity.application_name = $1`,
			applicationName,
		).Scan(&waiting); err != nil {
			t.Fatalf("count advisory lock waiters: %v", err)
		}
		if waiting >= want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf(
				"only %d of %d concurrent moves reached the advisory lock; the hierarchy lock is not serializing",
				waiting,
				want,
			)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestExecuteSerializesConcurrentParentChanges(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping section concurrency integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), integrationTestTimeout)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	applicationName := "comledge-integration-" + uuid.NewV7().String()
	if config.ConnConfig.RuntimeParams == nil {
		config.ConnConfig.RuntimeParams = map[string]string{}
	}
	config.ConnConfig.RuntimeParams["application_name"] = applicationName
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
	if err := pool.QueryRow(ctx, `SELECT 1 FROM sections LIMIT 1`).Scan(&probe); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("test database is not migrated: %v", err)
	}

	seed := seedSectionTrees(t, ctx, pool)

	repository := postgres.NewSectionRepository(pool)
	manager := txpostgres.NewPostgresManager(pool)
	ready := make(chan struct{}, 2)
	release := make(chan struct{})

	held := make(chan struct{})
	coordinator := make(chan error, 1)
	go func() {
		coordinator <- manager.Within(ctx, func(ctx context.Context) error {
			if err := repository.LockHierarchy(ctx); err != nil {
				return err
			}
			close(held)
			for range 2 {
				select {
				case <-ready:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
			return nil
		})
	}()
	select {
	case <-held:
	case <-ctx.Done():
		t.Fatal("timed out acquiring the coordinator hierarchy lock")
	}

	results := make(chan error, 2)
	move := func(section, parent uuid.UUID) {
		store := &signalingStore{SectionStore: repository, ready: ready}
		useCase := New(
			store,
			authorize.NewChecker(manageReader{}),
			&mutationAuditStore{recorder: &callRecorder{}},
			manager,
			mutationClock{},
		)
		results <- useCase.Execute(ctx, Command{
			ActorID:   seed.actor,
			SectionID: section,
			ParentID:  &parent,
			Name:      integrationSectionName(section),
			Slug:      integrationSectionSlug(section),
			SortOrder: 1,
		})
	}
	go move(seed.a, seed.d)
	go move(seed.c, seed.b)

	waitForAdvisoryWaiters(t, ctx, pool, applicationName, 2)
	close(release)

	moveErrors := make([]error, 0, 2)
	for range 2 {
		select {
		case err := <-results:
			moveErrors = append(moveErrors, err)
		case <-ctx.Done():
			t.Fatal("timed out waiting for the concurrent moves")
		}
	}
	select {
	case err := <-coordinator:
		if err != nil {
			t.Fatalf("coordinator transaction failed: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for the coordinator transaction")
	}

	successes := 0
	cycles := 0
	for _, err := range moveErrors {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ports.ErrSectionCycle):
			cycles++
		default:
			t.Fatalf("unexpected move error: %v", err)
		}
	}
	if successes != 1 || cycles != 1 {
		t.Fatalf("successes=%d cycles=%d, want exactly one of each", successes, cycles)
	}
	assertNoSectionCycle(t, ctx, pool, seed)
}
