package listcreateleveloptions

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
	typeIDs        []domain.ArticleTypeID
	levelIDs       []domain.ArticleLevelID
	levelItems     []domain.ArticleLevel
	listedLevelIDs []domain.ArticleLevelID
}

func (stub *stubStore) ActiveArticleTypeIDs(context.Context) ([]domain.ArticleTypeID, error) {
	return stub.typeIDs, nil
}

func (stub *stubStore) ActiveArticleLevelIDs(context.Context) ([]domain.ArticleLevelID, error) {
	return stub.levelIDs, nil
}

func (stub *stubStore) ListArticleTypesByIDs(
	context.Context,
	[]domain.ArticleTypeID,
	string,
	string,
	int32,
) ([]domain.ArticleType, string, string, error) {
	return nil, "", "", nil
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

func TestExecuteLevelsRequiresActiveType(t *testing.T) {
	typeA, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelA, _ := domain.NewArticleLevelID(uuid.NewV7())
	store := &stubStore{levelIDs: []domain.ArticleLevelID{levelA}}
	authorizer := &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelA.String(): true},
	}

	result, err := New(store, authorizer).Execute(
		context.Background(),
		Command{
			ActorID:       uuid.NewV7(),
			ArticleTypeID: typeA.UUID(),
			Limit:         20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Levels) != 0 || store.listedLevelIDs != nil {
		t.Fatalf("result = %#v, listed = %v", result, store.listedLevelIDs)
	}
}

func TestExecuteLevelsKeepsOnlyAllowedLevels(t *testing.T) {
	typeA, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelA, _ := domain.NewArticleLevelID(uuid.NewV7())
	levelB, _ := domain.NewArticleLevelID(uuid.NewV7())
	store := &stubStore{
		typeIDs:  []domain.ArticleTypeID{typeA},
		levelIDs: []domain.ArticleLevelID{levelA, levelB},
		levelItems: []domain.ArticleLevel{
			domain.NewArticleLevel(levelA, "level-a", "Level A", "", 1, time.Unix(0, 0)),
			domain.NewArticleLevel(levelB, "level-b", "Level B", "", 2, time.Unix(0, 0)),
		},
	}
	authorizer := &stubAuthorizer{
		allowed: map[string]bool{typeA.String() + "|" + levelB.String(): true},
	}

	result, err := New(store, authorizer).Execute(
		context.Background(),
		Command{
			ActorID:       uuid.NewV7(),
			ArticleTypeID: typeA.UUID(),
			Limit:         20,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(store.listedLevelIDs, []domain.ArticleLevelID{levelB}) {
		t.Fatalf("listed level ids = %v, want only %s", store.listedLevelIDs, levelB)
	}
	if len(result.Levels) != 1 || result.Levels[0].ID() != levelB {
		t.Fatalf("result levels = %#v, want only %s", result.Levels, levelB)
	}
	if result.NextCursor != "next" || result.PrevCursor != "prev" {
		t.Fatalf("result cursors = %q/%q", result.NextCursor, result.PrevCursor)
	}
}

func TestExecuteLevelsRejectsInvalidTypeID(t *testing.T) {
	store := &stubStore{}
	_, err := New(store, &stubAuthorizer{}).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), ArticleTypeID: uuid.Nil()},
	)
	if err == nil {
		t.Fatal("expected an invalid article type id error")
	}
}
