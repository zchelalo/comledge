package listcreateoptions

import (
	"context"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type stubAuthorizer struct {
	actor   authorize.Actor
	allowed map[string]bool
	err     error
}

func (stub *stubAuthorizer) ScopeRules(
	context.Context,
	domain.UserID,
) (authorize.Actor, error) {
	return stub.actor, stub.err
}

func (stub *stubAuthorizer) AllowsTypeLevel(
	_ authorize.Actor,
	typeID domain.ArticleTypeID,
	levelID domain.ArticleLevelID,
	_ string,
) bool {
	return stub.allowed[typeID.String()+"|"+levelID.String()]
}

type stubStore struct {
	typeIDs        []domain.ArticleTypeID
	levelIDs       []domain.ArticleLevelID
	typeItems      []domain.ArticleType
	levelItems     []domain.ArticleLevel
	listedTypeIDs  []domain.ArticleTypeID
	listedLevelIDs []domain.ArticleLevelID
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
	_ context.Context,
	ids []domain.ArticleLevelID,
	_, _ string,
	_ int32,
) ([]domain.ArticleLevel, string, string, error) {
	stub.listedLevelIDs = ids
	allowed := make(map[domain.ArticleLevelID]bool, len(ids))
	for _, id := range ids {
		allowed[id] = true
	}
	items := make([]domain.ArticleLevel, 0, len(stub.levelItems))
	for _, item := range stub.levelItems {
		if allowed[item.ID()] {
			items = append(items, item)
		}
	}
	return items, "next", "prev", nil
}

func newIDs(t *testing.T) (domain.ArticleTypeID, domain.ArticleTypeID, domain.ArticleLevelID, domain.ArticleLevelID) {
	t.Helper()
	typeA, _ := domain.NewArticleTypeID(uuid.NewV7())
	typeB, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelA, _ := domain.NewArticleLevelID(uuid.NewV7())
	levelB, _ := domain.NewArticleLevelID(uuid.NewV7())
	return typeA, typeB, levelA, levelB
}

func TestExecuteTypesKeepsOnlyTypesWithAnAllowedLevel(t *testing.T) {
	typeA, typeB, levelA, _ := newIDs(t)
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA, typeB},
		levelIDs: []domain.ArticleLevelID{levelA},
		typeItems: []domain.ArticleType{
			newType(typeA, "type-a", "Type A"),
			newType(typeB, "type-b", "Type B"),
		},
	}
	authorizer := &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelA.String(): true},
	}
	useCase := New(store, authorizer)

	result, err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		Kind:    "types",
		Limit:   20,
	})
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

func TestExecuteTypesReturnsEmptyWithoutAllowedPairs(t *testing.T) {
	typeA, _, levelA, _ := newIDs(t)
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA},
		levelIDs: []domain.ArticleLevelID{levelA},
	}
	useCase := New(store, &stubAuthorizer{allowed: map[string]bool{}})

	result, err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		Kind:    "types",
		Limit:   20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Types) != 0 || store.listedTypeIDs != nil {
		t.Fatalf("result = %#v, listed = %v", result, store.listedTypeIDs)
	}
}

func TestExecuteLevelsRequiresActiveType(t *testing.T) {
	typeA, _, levelA, _ := newIDs(t)
	store := &stubStore{
		levelIDs: []domain.ArticleLevelID{levelA},
	}
	useCase := New(store, &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelA.String(): true},
	})

	result, err := useCase.Execute(context.Background(), Command{
		ActorID:       uuid.NewV7(),
		Kind:          "levels",
		ArticleTypeID: typeA.UUID(),
		Limit:         20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Levels) != 0 || store.listedLevelIDs != nil {
		t.Fatalf("result = %#v, listed = %v", result, store.listedLevelIDs)
	}
}

func TestExecuteLevelsKeepsOnlyAllowedLevels(t *testing.T) {
	typeA, _, levelA, levelB := newIDs(t)
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA},
		levelIDs: []domain.ArticleLevelID{levelA, levelB},
		levelItems: []domain.ArticleLevel{
			newLevel(levelA, "level-a", "Level A"),
			newLevel(levelB, "level-b", "Level B"),
		},
	}
	useCase := New(store, &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelB.String(): true},
	})

	result, err := useCase.Execute(context.Background(), Command{
		ActorID:       uuid.NewV7(),
		Kind:          "levels",
		ArticleTypeID: typeA.UUID(),
		Limit:         20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(store.listedLevelIDs, []domain.ArticleLevelID{levelB}) {
		t.Fatalf("listed level ids = %v, want only %s", store.listedLevelIDs, levelB)
	}
	if len(result.Levels) != 1 || result.Levels[0].ID() != levelB {
		t.Fatalf("result levels = %#v, want only %s", result.Levels, levelB)
	}
}

func newType(id domain.ArticleTypeID, key, name string) domain.ArticleType {
	return domain.NewArticleType(id, key, name, "", false, false, false, time.Unix(0, 0))
}

func newLevel(id domain.ArticleLevelID, key, name string) domain.ArticleLevel {
	return domain.NewArticleLevel(id, key, name, "", 1, time.Unix(0, 0))
}
