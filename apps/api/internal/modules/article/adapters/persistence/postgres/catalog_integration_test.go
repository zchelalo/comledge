//go:build integration

package postgres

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
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

// This test runs only against a disposable, already migrated PostgreSQL database
// provided through COMLEDGE_TEST_DATABASE_URL, like the section concurrency
// integration test. It proves the allow-list is applied in SQL before
// pagination, so an allowed catalog row is not lost behind a page of denied
// rows.
func TestCatalogRepositoryFiltersBeforePaginating(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping catalog filtering integration test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database dsn: %v", err)
	}
	config.MaxConns = 4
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
	if err := pool.QueryRow(ctx, `SELECT 1 FROM article_types LIMIT 1`).Scan(&probe); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("test database is not migrated: %v", err)
	}

	// Unique per run so parallel or repeated runs do not overwrite each other.
	// Only the last byte varies, which keeps the ordering deterministic: the
	// allowed type and level are the smallest ids, so a page without the
	// allow-list would never include them.
	base := uuid.NewV7()
	// The trailing segment is random, unlike the time-ordered prefix.
	unique := base.String()[24:]
	typeIDs := []uuid.UUID{
		catalogTestID(base, 1),
		catalogTestID(base, 2),
		catalogTestID(base, 3),
		catalogTestID(base, 4),
		catalogTestID(base, 5),
	}
	deletedTypeID := catalogTestID(base, 6)
	levelIDs := []uuid.UUID{
		catalogTestID(base, 7),
		catalogTestID(base, 8),
	}
	allTypeIDs := append([]uuid.UUID{deletedTypeID}, typeIDs...)
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_types WHERE id = ANY($1)`,
			allTypeIDs,
		); err != nil {
			t.Errorf("cleanup integration article types: %v", err)
		}
		if _, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM article_levels WHERE id = ANY($1)`,
			levelIDs,
		); err != nil {
			t.Errorf("cleanup integration article levels: %v", err)
		}
	})

	for index, id := range typeIDs {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_types (id, key, name) VALUES ($1, $2, $3)`,
			id,
			fmt.Sprintf("it-cat-type-%d-%s", index, unique),
			fmt.Sprintf("IT Catalog Type %d %s", index, unique),
		); err != nil {
			t.Fatalf("seed article type: %v", err)
		}
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_types (id, key, name, deleted_at) VALUES ($1, $2, $3, now())`,
		deletedTypeID,
		fmt.Sprintf("it-cat-type-deleted-%s", unique),
		fmt.Sprintf("IT Catalog Type Deleted %s", unique),
	); err != nil {
		t.Fatalf("seed deleted article type: %v", err)
	}
	for index, id := range levelIDs {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_levels (id, key, name, sort_order) VALUES ($1, $2, $3, $4)`,
			id,
			fmt.Sprintf("it-cat-level-%d-%s", index, unique),
			fmt.Sprintf("IT Catalog Level %d %s", index, unique),
			index,
		); err != nil {
			t.Fatalf("seed article level: %v", err)
		}
	}

	repository := NewCatalogRepository(pool)

	// The allowed type is the smallest id, so an unfiltered page of two rows
	// would never include it. The filtered query must return it anyway, which is
	// only possible if the allow-list is applied before LIMIT.
	allowedType, err := domain.NewArticleTypeID(typeIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	types, _, _, err := repository.ListArticleTypesByIDs(
		ctx,
		[]domain.ArticleTypeID{allowedType},
		"",
		"",
		2,
	)
	if err != nil {
		t.Fatalf("filtered article types: %v", err)
	}
	if len(types) != 1 || types[0].ID() != allowedType {
		t.Fatalf("filtered article types = %#v, want only %s", types, typeIDs[0])
	}

	// The same ordering applies to levels: the allowed level is the smallest id.
	allowedLevel, err := domain.NewArticleLevelID(levelIDs[0])
	if err != nil {
		t.Fatal(err)
	}
	levels, _, _, err := repository.ListArticleLevelsByIDs(
		ctx,
		[]domain.ArticleLevelID{allowedLevel},
		"",
		"",
		1,
	)
	if err != nil {
		t.Fatalf("filtered article levels: %v", err)
	}
	if len(levels) != 1 || levels[0].ID() != allowedLevel {
		t.Fatalf("filtered article levels = %#v, want only %s", levels, levelIDs[0])
	}

	activeTypes, err := repository.ActiveArticleTypeIDs(ctx)
	if err != nil {
		t.Fatalf("active article types: %v", err)
	}
	if !containsArticleTypeID(activeTypes, allowedType) {
		t.Fatalf("active article types do not include %s", typeIDs[0])
	}
	deletedType, err := domain.NewArticleTypeID(deletedTypeID)
	if err != nil {
		t.Fatal(err)
	}
	if containsArticleTypeID(activeTypes, deletedType) {
		t.Fatalf("active article types include the soft-deleted %s", deletedTypeID)
	}

	empty, _, _, err := repository.ListArticleTypesByIDs(
		ctx,
		[]domain.ArticleTypeID{deletedType},
		"",
		"",
		10,
	)
	if err != nil {
		t.Fatalf("soft-deleted article types: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("soft-deleted article types = %d, want 0", len(empty))
	}
}

func catalogTestID(base uuid.UUID, suffix byte) uuid.UUID {
	id := base
	id[15] = suffix
	return id
}

func containsArticleTypeID(ids []domain.ArticleTypeID, target domain.ArticleTypeID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
