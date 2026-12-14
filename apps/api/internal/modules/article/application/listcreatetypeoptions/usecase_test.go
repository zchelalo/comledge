package listcreatetypeoptions

import (
	"context"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type stubAuthorizer struct {
	actor   ports.AuthorizationActor
	allowed map[string]bool
}

func (stub *stubAuthorizer) ScopeRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationActor, error) {
	return stub.actor, nil
}

func (stub *stubAuthorizer) AllowsTypeLevel(
	_ ports.AuthorizationActor,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
	_ string,
) bool {
	return stub.allowed[typeID.String()+"|"+levelID.String()]
}

type stubStore struct {
	typeIDs       []domain.ArticleTypeID
	levelIDs      []domain.ArticleLevelID
	typeItems     []domain.ArticleType
	listedTypeIDs []domain.ArticleTypeID
}

func (stub *stubStore) ActiveArticleTypeIDs(context.Context) ([]domain.ArticleTypeID, error) {
	return stub.typeIDs, nil
}

func (stub *stubStore) ActiveArticleLevelIDs(context.Context) ([]domain.ArticleLevelID, error) {
	return stub.levelIDs, nil
}

func (stub *stubStore) ListArticleTypesByIDs(
	_ context.Context,
	ids []domain.ArticleTypeID,
	_, _ string,
	_ int32,
) ([]domain.ArticleType, string, string, error) {
	stub.listedTypeIDs = ids
	allowed := make(map[domain.ArticleTypeID]bool, len(ids))
	for _, id := range ids {
		allowed[id] = true
	}
	items := make([]domain.ArticleType, 0, len(stub.typeItems))
	for _, item := range stub.typeItems {
		if allowed[item.ID()] {
			items = append(items, item)
		}
	}
	return items, "next", "prev", nil
}

func (stub *stubStore) ListArticleLevelsByIDs(
	context.Context,
	[]domain.ArticleLevelID,
	string,
	string,
	int32,
) ([]domain.ArticleLevel, string, string, error) {
	return nil, "", "", nil
}

func TestExecuteKeepsOnlyTypesWithAnAllowedLevel(t *testing.T) {
	typeA, _ := domain.NewArticleTypeID(uuid.NewV7())
	typeB, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelA, _ := domain.NewArticleLevelID(uuid.NewV7())
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA, typeB},
		levelIDs: []domain.ArticleLevelID{levelA},
		typeItems: []domain.ArticleType{
			domain.NewArticleType(typeA, "type-a", "Type A", "", false, false, false, time.Unix(0, 0)),
			domain.NewArticleType(typeB, "type-b", "Type B", "", false, false, false, time.Unix(0, 0)),
		},
	}
	authorizer := &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelA.String(): true},
	}

	result, err := New(store, authorizer).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(store.listedTypeIDs, []domain.ArticleTypeID{typeA}) {
		t.Fatalf("listed type ids = %v, want only %s", store.listedTypeIDs, typeA)
	}
	if len(result.Types) != 1 || result.Types[0].ID() != typeA {
		t.Fatalf("result types = %#v, want only %s", result.Types, typeA)
	}
	if result.NextCursor != "next" || result.PrevCursor != "prev" {
		t.Fatalf("result cursors = %q/%q", result.NextCursor, result.PrevCursor)
	}
}

func TestExecuteReturnsEmptyWithoutAllowedPairs(t *testing.T) {
	typeA, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelA, _ := domain.NewArticleLevelID(uuid.NewV7())
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA},
		levelIDs: []domain.ArticleLevelID{levelA},
	}

	result, err := New(store, &stubAuthorizer{allowed: map[string]bool{}}).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Limit: 20},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Types) != 0 || store.listedTypeIDs != nil {
		t.Fatalf("result = %#v, listed = %v", result, store.listedTypeIDs)
	}
}
