//go:build integration

package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

// This test runs only against a disposable, already migrated PostgreSQL database
// provided through COMLEDGE_TEST_DATABASE_URL. It exercises the real JSONPath
// normalization in both reference queries, which unit tests cannot validate.
func TestInlineImageReferenceNormalizationIntegration(t *testing.T) {
	dsn := os.Getenv("COMLEDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("COMLEDGE_TEST_DATABASE_URL is not set; skipping inline image reference integration test")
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
	if _, err := pool.Exec(ctx, `SELECT inline_image FROM article_files LIMIT 1`); err != nil &&
		!errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("test database is not migrated: %v", err)
	}

	now := time.Now().UTC()
	base := uuid.NewV7()
	userID := inlineTestID(base, 1)
	typeID := inlineTestID(base, 2)
	levelID := inlineTestID(base, 3)
	articleID := inlineTestID(base, 4)
	versionID := inlineTestID(base, 5)
	referencedFileID := inlineTestID(base, 6)
	orphanFileID := inlineTestID(base, 7)
	recentErrorFileID := inlineTestID(base, 8)
	staleErrorFileID := inlineTestID(base, 9)
	oldUpdatedFileID := inlineTestID(base, 10)
	attachmentOneID := inlineTestID(base, 11)
	attachmentTwoID := inlineTestID(base, 12)
	unique := base.String()[24:]

	// A valid reference in an uppercase, braced representation must be detected.
	braced := "{" + strings.ToUpper(referencedFileID.String()) + "}"
	content := fmt.Sprintf(
		`{"type":"doc","content":[{"type":"image","attrs":{"file_id":%q}}]}`,
		braced,
	)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		for _, statement := range []string{
			`DELETE FROM article_files WHERE article_id = $1`,
			`DELETE FROM article_versions WHERE id = $1`,
			`DELETE FROM article_slug_routes WHERE article_id = $1`,
			`DELETE FROM articles WHERE id = $1`,
			`DELETE FROM article_levels WHERE id = $1`,
			`DELETE FROM article_types WHERE id = $1`,
			`DELETE FROM users WHERE id = $1`,
		} {
			id := articleID
			switch {
			case strings.Contains(statement, "article_versions"):
				id = versionID
			case strings.Contains(statement, "article_levels"):
				id = levelID
			case strings.Contains(statement, "article_types"):
				id = typeID
			case strings.Contains(statement, "users"):
				id = userID
			}
			if _, err := pool.Exec(cleanupCtx, statement, id); err != nil {
				t.Errorf("cleanup integration inline file: %v", err)
			}
		}
	})

	if _, err := pool.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, $3)`,
		userID,
		fmt.Sprintf("it-inline-%s@example.test", unique),
		"test",
	); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_types (id, key, name) VALUES ($1, $2, $3)`,
		typeID,
		fmt.Sprintf("it-inline-type-%s", unique),
		fmt.Sprintf("IT Inline Type %s", unique),
	); err != nil {
		t.Fatalf("seed article type: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_levels (id, key, name, sort_order) VALUES ($1, $2, $3, $4)`,
		levelID,
		fmt.Sprintf("it-inline-level-%s", unique),
		fmt.Sprintf("IT Inline Level %s", unique),
		0,
	); err != nil {
		t.Fatalf("seed article level: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO articles (id, slug, article_type_id, article_level_id, created_by, owner_id)
		 VALUES ($1, $2, $3, $4, $5, $5)`,
		articleID,
		fmt.Sprintf("it-inline-%s", unique),
		typeID,
		levelID,
		userID,
	); err != nil {
		t.Fatalf("seed article: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_versions (id, article_id, version_number, title, content_json, content_text, status, created_by, last_updated_by)
		 VALUES ($1, $2, 1, 'IT Inline', $3::jsonb, 'text', 'draft'::article_version_status, $4, $4)`,
		versionID,
		articleID,
		content,
		userID,
	); err != nil {
		t.Fatalf("seed article version: %v", err)
	}
	uploadedAt := time.Now().UTC().Add(-2 * time.Hour)
	for index, fileID := range []uuid.UUID{referencedFileID, orphanFileID} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, inline_image)
			 VALUES ($1, $2, $3, $4, 'image/png', 10, 'available', 's3', $5, $6, true)`,
			fileID,
			articleID,
			fmt.Sprintf("inline-%d.png", index),
			fmt.Sprintf("articles/it-inline-%s-%d.png", unique, index),
			userID,
			uploadedAt,
		); err != nil {
			t.Fatalf("seed article file: %v", err)
		}
	}

	// Errored uploads only reappear after the retry cooldown. The last entry has
	// an older updated_at but a newer created_at, so it must still be selected
	// first when the query prioritizes the last attempt.
	for index, entry := range []struct {
		id        uuid.UUID
		createdAt time.Time
		updatedAt time.Time
	}{
		{recentErrorFileID, now.Add(-2 * time.Hour), now},
		{staleErrorFileID, now.Add(-2 * time.Hour), now.Add(-time.Hour)},
		{oldUpdatedFileID, now.Add(-90 * time.Minute), time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)},
	} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, created_at, updated_at, inline_image)
			 VALUES ($1, $2, $3, $4, 'application/pdf', 10, 'error'::article_file_status, 's3', $5, $6, $7, false)`,
			entry.id,
			articleID,
			fmt.Sprintf("upload-%d.pdf", index),
			fmt.Sprintf("articles/it-upload-%s-%d.pdf", unique, index),
			userID,
			entry.createdAt,
			entry.updatedAt,
		); err != nil {
			t.Fatalf("seed upload file: %v", err)
		}
	}

	for index, fileID := range []uuid.UUID{attachmentOneID, attachmentTwoID} {
		if _, err := pool.Exec(
			ctx,
			`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, inline_image)
			 VALUES ($1, $2, $3, $4, 'application/pdf', 10, 'available', 's3', $5, $6, false)`,
			fileID,
			articleID,
			fmt.Sprintf("attachment-%d.pdf", index),
			fmt.Sprintf("articles/it-attachment-%s-%d.pdf", unique, index),
			userID,
			uploadedAt,
		); err != nil {
			t.Fatalf("seed attachment file: %v", err)
		}
	}

	article, err := domain.NewArticleID(articleID)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := domain.NewArticleFileID(referencedFileID)
	if err != nil {
		t.Fatal(err)
	}
	referenced, err := NewVersionRepository(pool).ReferencesFile(ctx, article, canonical)
	if err != nil {
		t.Fatalf("version references file: %v", err)
	}
	if !referenced {
		t.Fatal("an uppercase braced file reference was not detected")
	}

	stale, err := NewFileRepository(pool).ListStaleInlineImagesForCleanup(
		ctx,
		time.Now().UTC().Add(time.Hour),
		50,
	)
	if err != nil {
		t.Fatalf("list stale inline images: %v", err)
	}
	if !containsIntegrationFileID(stale, orphanFileID) {
		t.Fatal("an unreferenced inline image was not selected for cleanup")
	}
	if containsIntegrationFileID(stale, referencedFileID) {
		t.Fatal("a referenced inline image was selected for cleanup")
	}

	fileRepository := NewFileRepository(pool)
	uploads, err := fileRepository.ListStaleForCleanup(
		ctx,
		now.Add(-time.Hour),
		now.Add(-15*time.Minute),
		50,
	)
	if err != nil {
		t.Fatalf("list stale uploads: %v", err)
	}
	if containsIntegrationFileID(uploads, recentErrorFileID) {
		t.Fatal("an errored upload inside the retry cooldown was selected")
	}
	if !containsIntegrationFileID(uploads, staleErrorFileID) {
		t.Fatal("an errored upload past the retry cooldown was not selected")
	}

	first, err := fileRepository.ListStaleForCleanup(ctx, now, now, 1)
	if err != nil {
		t.Fatalf("list first stale upload: %v", err)
	}
	if len(first) != 1 || first[0].ID().UUID() != oldUpdatedFileID {
		t.Fatalf("cleanup did not prefer the oldest retry attempt: %v", first)
	}

	firstAttachments, next, err := fileRepository.ListByArticle(ctx, article, "", 1)
	if err != nil {
		t.Fatalf("list first attachment page: %v", err)
	}
	if len(firstAttachments) != 1 ||
		firstAttachments[0].ID().UUID() != attachmentTwoID {
		t.Fatalf("first attachment page = %v, want %s", firstAttachments, attachmentTwoID)
	}
	if next == "" {
		t.Fatal("first attachment page did not return a cursor")
	}
	secondAttachments, next, err := fileRepository.ListByArticle(ctx, article, next, 1)
	if err != nil {
		t.Fatalf("list second attachment page: %v", err)
	}
	if len(secondAttachments) != 1 ||
		secondAttachments[0].ID().UUID() != attachmentOneID {
		t.Fatalf("second attachment page = %v, want %s", secondAttachments, attachmentOneID)
	}
	if next != "" {
		t.Fatalf(
			"attachment pagination included inline images or non-available files; next cursor = %q",
			next,
		)
	}

	// Export only embeds files that may be read: a soft-deleted row and a row
	// still waiting for confirmation must not appear, and the lookup is scoped
	// to the requested article.
	deletedFileID := inlineTestID(base, 20)
	uploadingFileID := inlineTestID(base, 21)
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, uploaded_at, inline_image, deleted_at)
		 VALUES ($1, $2, 'deleted.png', $3, 'image/png', 10, 'available', 's3', $4, $5, true, now())`,
		deletedFileID,
		articleID,
		fmt.Sprintf("articles/it-deleted-%s.png", unique),
		userID,
		uploadedAt,
	); err != nil {
		t.Fatalf("seed deleted file: %v", err)
	}
	if _, err := pool.Exec(
		ctx,
		`INSERT INTO article_files (id, article_id, original_name, storage_path, mime_type, size_bytes, status, storage_provider, uploaded_by, inline_image)
		 VALUES ($1, $2, 'uploading.png', $3, 'image/png', 10, 'uploading'::article_file_status, 's3', $4, true)`,
		uploadingFileID,
		articleID,
		fmt.Sprintf("articles/it-uploading-%s.png", unique),
		userID,
	); err != nil {
		t.Fatalf("seed uploading file: %v", err)
	}

	deleted, err := domain.NewArticleFileID(deletedFileID)
	if err != nil {
		t.Fatal(err)
	}
	uploading, err := domain.NewArticleFileID(uploadingFileID)
	if err != nil {
		t.Fatal(err)
	}
	embeddable, err := fileRepository.AvailableByIDsForArticle(
		ctx,
		article,
		[]domain.ArticleFileID{canonical, deleted, uploading},
	)
	if err != nil {
		t.Fatalf("list embeddable files: %v", err)
	}
	if !containsIntegrationFileID(embeddable, referencedFileID) {
		t.Fatal("an available file was not returned for export")
	}
	if containsIntegrationFileID(embeddable, deletedFileID) {
		t.Fatal("a soft-deleted file was returned for export")
	}
	if containsIntegrationFileID(embeddable, uploadingFileID) {
		t.Fatal("an uploading file was returned for export")
	}

	otherArticleID, err := domain.NewArticleID(uuid.NewV7())
	if err != nil {
		t.Fatal(err)
	}
	none, err := fileRepository.AvailableByIDsForArticle(
		ctx,
		otherArticleID,
		[]domain.ArticleFileID{canonical},
	)
	if err != nil {
		t.Fatalf("list embeddable files for another article: %v", err)
	}
	if len(none) != 0 {
		t.Fatal("the export lookup leaked a file from another article")
	}
}

func inlineTestID(base uuid.UUID, suffix byte) uuid.UUID {
	id := base
	id[15] = suffix
	return id
}

func containsIntegrationFileID(files []domain.ArticleFile, target uuid.UUID) bool {
	for _, file := range files {
		if file.ID().UUID() == target {
			return true
		}
	}
	return false
}
