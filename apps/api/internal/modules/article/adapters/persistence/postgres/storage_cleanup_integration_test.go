//go:build integration

package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

// TestFileRepositoryStorageDeletionLifecycle covers the claim token used by the
// cleanup worker: only one attempt may own a due row, a completed row leaves the
// queue, and a failed attempt keeps the row for a later retry.
func TestFileRepositoryStorageDeletionLifecycle(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping storage cleanup integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	config.MaxConns = 4
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping test database: %v", err)
	}

	base := uuid.NewV7()
	unique := base.String()[24:]
	userID := storageCleanupID(base, 1)
	typeID := storageCleanupID(base, 2)
	levelID := storageCleanupID(base, 3)
	articleID := storageCleanupID(base, 4)
	fileID := storageCleanupID(base, 5)
	storagePath := fmt.Sprintf("articles/it-cleanup-%s.png", unique)
	now := time.Now().UTC()

	if _, err := pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3)`,
		userID,
		fmt.Sprintf("it-cleanup-%s@example.test", unique),
		"test",
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_types (id, key, name) VALUES ($1, $2, $3)`,
		typeID,
		fmt.Sprintf("it-cleanup-type-%s", unique),
		fmt.Sprintf("IT Cleanup Type %s", unique),
	); err != nil {
		t.Fatalf("seed article type: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_levels (id, key, name, sort_order) VALUES ($1, $2, $3, $4)`,
		levelID,
		fmt.Sprintf("it-cleanup-level-%s", unique),
		fmt.Sprintf("IT Cleanup Level %s", unique),
		0,
	); err != nil {
		t.Fatalf("seed article level: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO articles (id, slug, article_type_id, article_level_id, created_by, owner_id)
		 VALUES ($1, $2, $3, $4, $5, $5)`,
		articleID,
		fmt.Sprintf("it-cleanup-%s", unique),
		typeID,
		levelID,
		userID,
	); err != nil {
		t.Fatalf("seed article: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, deleted_at, storage_delete_after)
		 VALUES ($1, $2, 'cleanup.png', $3, 'image/png', 10, 'deleted'::article_file_status, 's3', $4, $5, $5)`,
		fileID,
		articleID,
		storagePath,
		userID,
		now.Add(-time.Minute),
	); err != nil {
		t.Fatalf("seed article file: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		statements := []struct {
			id    uuid.UUID
			query string
		}{
			{fileID, `DELETE FROM article_files WHERE id = $1`},
			{articleID, `DELETE FROM article_slug_routes WHERE article_id = $1`},
			{articleID, `DELETE FROM articles WHERE id = $1`},
			{levelID, `DELETE FROM article_levels WHERE id = $1`},
			{typeID, `DELETE FROM article_types WHERE id = $1`},
			{userID, `DELETE FROM users WHERE id = $1`},
		}
		for _, statement := range statements {
			if _, err := pool.Exec(cleanupCtx, statement.query, statement.id); err != nil {
				t.Errorf("cleanup storage lifecycle: %v", err)
			}
		}
	})

	repository := NewFileRepository(pool)
	candidates, err := repository.ListStorageDeletionCandidates(ctx, now, 100)
	if err != nil {
		t.Fatalf("list candidates: %v", err)
	}
	candidate, found := findStorageCandidate(candidates, fileID)
	if !found {
		t.Fatalf("expected candidate for %s", fileID)
	}
	if candidate.StoragePath != storagePath {
		t.Fatalf("storage_path=%q", candidate.StoragePath)
	}

	claimedUntil := now.Add(10 * time.Minute)
	claimed, err := repository.ClaimStorageDeletion(ctx, candidate, claimedUntil, now)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if !claimed {
		t.Fatal("the first worker must claim the deletion")
	}
	secondClaim, err := repository.ClaimStorageDeletion(ctx, candidate, claimedUntil, now)
	if err != nil {
		t.Fatalf("second claim: %v", err)
	}
	if secondClaim {
		t.Fatal("a second worker must not claim an already claimed deletion")
	}

	if _, err = repository.CompleteStorageDeletion(ctx, candidate, claimedUntil, now); err != nil {
		t.Fatalf("complete: %v", err)
	}
	candidates, err = repository.ListStorageDeletionCandidates(ctx, now.Add(time.Hour), 100)
	if err != nil {
		t.Fatalf("list completed candidates: %v", err)
	}
	if _, found = findStorageCandidate(candidates, fileID); found {
		t.Fatal("a completed deletion must leave the queue")
	}

	var deletedAt *time.Time
	var scheduled *time.Time
	if err = pool.QueryRow(
		ctx,
		`SELECT storage_deleted_at, storage_delete_after FROM article_files WHERE id = $1`,
		fileID,
	).Scan(&deletedAt, &scheduled); err != nil {
		t.Fatalf("read cleanup columns: %v", err)
	}
	if deletedAt == nil || scheduled != nil {
		t.Fatalf("storage_deleted_at=%v storage_delete_after=%v", deletedAt, scheduled)
	}
}

func TestFileRepositoryStorageDeletionRetryKeepsTheRow(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping storage cleanup retry integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close)

	base := uuid.NewV7()
	unique := base.String()[24:]
	userID := storageCleanupID(base, 11)
	typeID := storageCleanupID(base, 12)
	levelID := storageCleanupID(base, 13)
	articleID := storageCleanupID(base, 14)
	fileID := storageCleanupID(base, 15)
	now := time.Now().UTC()

	if _, err = pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'test')`,
		userID,
		fmt.Sprintf("it-cleanup-retry-%s@example.test", unique),
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err = pool.Exec(
		ctx,
		`INSERT INTO article_types (id, key, name) VALUES ($1, $2, $3)`,
		typeID,
		fmt.Sprintf("it-cleanup-retry-type-%s", unique),
		fmt.Sprintf("IT Cleanup Retry Type %s", unique),
	); err != nil {
		t.Fatalf("seed article type: %v", err)
	}
	if _, err = pool.Exec(
		ctx,
		`INSERT INTO article_levels (id, key, name, sort_order) VALUES ($1, $2, $3, 0)`,
		levelID,
		fmt.Sprintf("it-cleanup-retry-level-%s", unique),
		fmt.Sprintf("IT Cleanup Retry Level %s", unique),
	); err != nil {
		t.Fatalf("seed article level: %v", err)
	}
	if _, err = pool.Exec(
		ctx,
		`INSERT INTO articles (id, slug, article_type_id, article_level_id, created_by, owner_id)
		 VALUES ($1, $2, $3, $4, $5, $5)`,
		articleID,
		fmt.Sprintf("it-cleanup-retry-%s", unique),
		typeID,
		levelID,
		userID,
	); err != nil {
		t.Fatalf("seed article: %v", err)
	}
	if _, err = pool.Exec(
		ctx,
		`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, deleted_at, storage_delete_after)
		 VALUES ($1, $2, 'retry.png', $3, 'image/png', 10, 'deleted'::article_file_status, 's3', $4, $5, $5)`,
		fileID,
		articleID,
		fmt.Sprintf("articles/it-cleanup-retry-%s.png", unique),
		userID,
		now.Add(-time.Minute),
	); err != nil {
		t.Fatalf("seed article file: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM article_files WHERE id = $1`, fileID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM article_slug_routes WHERE article_id = $1`, articleID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM articles WHERE id = $1`, articleID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM article_levels WHERE id = $1`, levelID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM article_types WHERE id = $1`, typeID)
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, userID)
	})

	repository := NewFileRepository(pool)
	candidates, err := repository.ListStorageDeletionCandidates(ctx, now, 100)
	if err != nil {
		t.Fatalf("list candidates: %v", err)
	}
	candidate, found := findStorageCandidate(candidates, fileID)
	if !found {
		t.Fatalf("expected candidate for %s", fileID)
	}

	claimedUntil := now.Add(10 * time.Minute)
	if claimed, claimErr := repository.ClaimStorageDeletion(ctx, candidate, claimedUntil, now); claimErr != nil || !claimed {
		t.Fatalf("claim=%v err=%v", claimed, claimErr)
	}
	retryAt := now.Add(15 * time.Minute)
	if _, err = repository.DeferStorageDeletion(ctx, candidate, claimedUntil, retryAt, now); err != nil {
		t.Fatalf("defer: %v", err)
	}

	due, err := repository.ListStorageDeletionCandidates(ctx, now.Add(time.Minute), 100)
	if err != nil {
		t.Fatalf("list deferred candidates: %v", err)
	}
	if _, found = findStorageCandidate(due, fileID); found {
		t.Fatal("a deferred deletion must not be due before its retry time")
	}
	due, err = repository.ListStorageDeletionCandidates(ctx, retryAt.Add(time.Second), 100)
	if err != nil {
		t.Fatalf("list retried candidates: %v", err)
	}
	if _, found = findStorageCandidate(due, fileID); !found {
		t.Fatal("a deferred deletion must be retried after its retry time")
	}
}

func storageCleanupID(base uuid.UUID, suffix byte) uuid.UUID {
	raw := base
	raw[len(raw)-1] = suffix
	return raw
}

func findStorageCandidate(
	candidates []domain.StorageDeletionCandidate,
	id uuid.UUID,
) (domain.StorageDeletionCandidate, bool) {
	for _, candidate := range candidates {
		if candidate.ID.UUID() == id {
			return candidate, true
		}
	}
	return domain.StorageDeletionCandidate{}, false
}
