package postgres

import (
	"testing"
	"time"
	"uuid"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

func TestShortArticleCandidatePageDoesNotReturnCursors(t *testing.T) {
	rows := []articleListRow{{article: articledb.Article{ID: uuid.NewV7()}}}
	next, prev := articleCursors(rows, "", false, domain.ArticleCollectionAll)
	if next != "" || prev != "" {
		t.Fatalf("cursors = (%q, %q)", next, prev)
	}
}

func TestContinueArticleCursorIncludesUpdatedAt(t *testing.T) {
	updatedAt := time.Now().UTC().Truncate(time.Microsecond)
	row := articleListRow{article: articledb.Article{
		ID:        uuid.NewV7(),
		UpdatedAt: ts(updatedAt),
	}}
	next, _ := articleCursors(
		[]articleListRow{row},
		"",
		true,
		domain.ArticleCollectionContinue,
	)
	decoded, err := decodeArticleCursor(next)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.UpdatedAt == nil || !decoded.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("cursor updated_at=%v", decoded.UpdatedAt)
	}
}
