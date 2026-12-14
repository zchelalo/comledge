package listleveloptions

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type stubCatalog struct {
	ports.CatalogStore
	levels []domain.ArticleLevel
}

func (stub stubCatalog) ListArticleLevels(
	context.Context,
	string,
	string,
	int32,
) ([]domain.ArticleLevel, string, string, error) {
	return stub.levels, "next", "prev", nil
}

func TestExecuteReturnsLevelsAndCursors(t *testing.T) {
	id, _ := domain.NewArticleLevelID(uuid.NewV7())
	item := domain.NewArticleLevel(
		id,
		"basic",
		"Basic",
		"",
		1,
		time.Unix(0, 0),
	)

	result, err := New(stubCatalog{levels: []domain.ArticleLevel{item}}).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Levels) != 1 || result.Levels[0].ID() != id {
		t.Fatalf("levels = %#v, want %s", result.Levels, id)
	}
	if result.NextCursor != "next" || result.PrevCursor != "prev" {
		t.Fatalf("cursors = %q/%q", result.NextCursor, result.PrevCursor)
	}
}

func TestExecuteRejectsNilActor(t *testing.T) {
	if _, err := New(stubCatalog{}).Execute(
		context.Background(),
		Command{ActorID: uuid.Nil()},
	); err == nil {
		t.Fatal("expected an invalid actor error")
	}
}
