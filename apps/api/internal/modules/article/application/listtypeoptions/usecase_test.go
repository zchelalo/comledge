package listtypeoptions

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
	types []domain.ArticleType
}

func (stub stubCatalog) ListArticleTypes(
	context.Context,
	string,
	string,
	int32,
) ([]domain.ArticleType, string, string, error) {
	return stub.types, "next", "prev", nil
}

func TestExecuteReturnsTypesAndCursors(t *testing.T) {
	id, _ := domain.NewArticleTypeID(uuid.NewV7())
	item := domain.NewArticleType(
		id,
		"guide",
		"Guide",
		"",
		false,
		false,
		false,
		time.Unix(0, 0),
	)

	result, err := New(stubCatalog{types: []domain.ArticleType{item}}).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Types) != 1 || result.Types[0].ID() != id {
		t.Fatalf("types = %#v, want %s", result.Types, id)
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
