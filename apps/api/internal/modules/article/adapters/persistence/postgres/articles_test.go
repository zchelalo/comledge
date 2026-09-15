package postgres

import (
	"testing"

	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"uuid"
)

func TestShortArticleCandidatePageDoesNotReturnCursors(t *testing.T) {
	rows := []articleListRow{{article: articledb.Article{ID: uuid.NewV7()}}}
	next, prev := articleCursors(rows, "", false)
	if next != "" || prev != "" {
		t.Fatalf("cursors = (%q, %q)", next, prev)
	}
}
