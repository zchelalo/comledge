package list

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type listStore struct {
	ports.ArticleStore
	batches []ports.ArticleListResult
	queries []ports.ArticleListQuery
}

func (store *listStore) List(_ context.Context, query ports.ArticleListQuery) (ports.ArticleListResult, error) {
	store.queries = append(store.queries, query)
	result := store.batches[0]
	store.batches = store.batches[1:]
	return result, nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	return store.articleType, nil
}

type authorizationReader struct {
	denied   domain.ArticleID
	editable bool
}

func (reader authorizationReader) GlobalRules(context.Context, domain.UserID) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (reader authorizationReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (reader authorizationReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	articleID domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (authorize.Actor, error) {
	actor := authorize.Actor{
		UserID:      userID,
		Global:      []authorize.Rule{{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow}},
		ArticleUser: map[domain.ArticleID][]authorize.Rule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]authorize.Rule{},
		TypeUser:    map[domain.ArticleTypeID][]authorize.Rule{}, TypeRole: map[domain.ArticleTypeID]map[domain.RoleID][]authorize.Rule{},
		LevelUser: map[domain.ArticleLevelID][]authorize.Rule{}, LevelRole: map[domain.ArticleLevelID]map[domain.RoleID][]authorize.Rule{},
		RoleGlobal: map[domain.RoleID][]authorize.Rule{},
	}
	if reader.editable {
		actor.Global = append(actor.Global, authorize.Rule{
			Permission: permissions.ArticleEdit,
			Effect:     enums.PermissionEffectAllow,
		})
	}
	if articleID == reader.denied {
		actor.ArticleUser[articleID] = []authorize.Rule{
			{Permission: permissions.ArticleView, Effect: enums.PermissionEffectDeny},
		}
	}
	return actor, nil
}

func TestExecuteFiltersContinueCollectionByEditPermission(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	article := newArticle(t, articleTypeID, articleLevelID)
	actorID := uuid.NewV7()

	for _, test := range []struct {
		name     string
		editable bool
		want     int
	}{
		{name: "viewer", editable: false, want: 0},
		{name: "editor", editable: true, want: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &listStore{batches: []ports.ArticleListResult{{
				Items: []ports.ArticleListItem{{Article: article, Title: "Draft"}},
			}}}
			useCase := New(
				store,
				catalogStore{articleType: articleType},
				authorize.NewChecker(authorizationReader{editable: test.editable}),
			)
			result, err := useCase.Execute(context.Background(), Command{
				ActorID:    actorID,
				Collection: domain.ArticleCollectionContinue.String(),
				Limit:      10,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Items) != test.want {
				t.Fatalf("items=%d want=%d", len(result.Items), test.want)
			}
			if store.queries[0].Collection != domain.ArticleCollectionContinue || store.queries[0].ActorID.UUID() != actorID {
				t.Fatalf("query=%#v", store.queries[0])
			}
		})
	}
}

func TestExecutePassesOwnedAndContributedCollectionsToStore(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	article := newArticle(t, articleTypeID, articleLevelID)
	actorID := uuid.NewV7()

	for _, collection := range []domain.ArticleCollection{
		domain.ArticleCollectionOwned,
		domain.ArticleCollectionContributed,
	} {
		t.Run(collection.String(), func(t *testing.T) {
			store := &listStore{batches: []ports.ArticleListResult{{
				Items: []ports.ArticleListItem{{Article: article, Title: "Article"}},
			}}}
			useCase := New(
				store,
				catalogStore{articleType: articleType},
				authorize.NewChecker(authorizationReader{}),
			)

			result, err := useCase.Execute(context.Background(), Command{
				ActorID:    actorID,
				Collection: collection.String(),
				Limit:      10,
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Items) != 1 {
				t.Fatalf("items=%d", len(result.Items))
			}
			if store.queries[0].Collection != collection || store.queries[0].ActorID.UUID() != actorID {
				t.Fatalf("query=%#v", store.queries[0])
			}
		})
	}
}

func TestExecuteRejectsInvalidCollection(t *testing.T) {
	useCase := New(&listStore{}, catalogStore{}, authorize.NewChecker(authorizationReader{}))
	_, err := useCase.Execute(context.Background(), Command{ActorID: uuid.NewV7(), Collection: "mine", Limit: 10})
	if err != ErrInvalidCollection {
		t.Fatalf("error=%v", err)
	}
}

func TestExecuteRefillsPageAndFiltersDeniedArticles(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	denied := newArticle(t, articleTypeID, articleLevelID)
	visible := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{
		{
			Items:      []ports.ArticleListItem{{Article: denied, Title: "secret"}},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, denied.ID().UUID()),
		},
		{Items: []ports.ArticleListItem{{Article: visible, Title: "visible"}}},
	}}
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	useCase := New(
		store,
		catalogStore{articleType: articleType},
		authorize.NewChecker(authorizationReader{denied: denied.ID()}),
	)

	result, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Search: "term", InContent: true, Limit: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].Article.ID() != visible.ID() || result.Items[0].Title != "visible" {
		t.Fatalf("items = %#v", result.Items)
	}
	if len(store.queries) != 2 || !store.queries[0].InContent || store.queries[0].Search != "term" {
		t.Fatalf("queries = %#v", store.queries)
	}
}

func TestExecuteReturnsImmediatePreviousVisiblePage(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	items := make([]ports.ArticleListItem, 0, 5)
	for _, title := range []string{"farthest-5", "farthest-4", "farthest-3", "nearest-2", "nearest-1"} {
		items = append(
			items,
			ports.ArticleListItem{Article: newArticle(t, articleTypeID, articleLevelID), Title: title},
		)
	}
	store := &listStore{batches: []ports.ArticleListResult{{Items: items}}}
	useCase := New(store, catalogStore{articleType: articleType}, authorize.NewChecker(authorizationReader{}))
	cursor := pagination.EncodeDirected(pagination.DirectionPrevious, uuid.NewV7())

	result, err := useCase.Execute(context.Background(), Command{ActorID: uuid.NewV7(), Cursor: cursor, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Items[0].Title != "nearest-2" || result.Items[1].Title != "nearest-1" {
		t.Fatalf("items = %#v", result.Items)
	}
}

func TestExecuteDoesNotReturnNextCursorAfterExhaustedRefill(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	first := newArticle(t, articleTypeID, articleLevelID)
	second := newArticle(t, articleTypeID, articleLevelID)
	continuation := pagination.EncodeDirected(pagination.DirectionNext, first.ID().UUID())
	store := &listStore{batches: []ports.ArticleListResult{
		{Items: []ports.ArticleListItem{{Article: first, Title: "first"}}, NextCursor: continuation},
		{Items: []ports.ArticleListItem{{Article: second, Title: "second"}}},
	}}
	useCase := New(store, catalogStore{articleType: articleType}, authorize.NewChecker(authorizationReader{}))

	result, err := useCase.Execute(context.Background(), Command{ActorID: uuid.NewV7(), Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(result.Items))
	}
	if result.NextCursor != "" {
		t.Fatalf("next cursor = %q, want empty", result.NextCursor)
	}
}

func newArticle(t *testing.T, typeID domain.ArticleTypeID, levelID domain.ArticleLevelID) domain.Article {
	t.Helper()
	id, _ := domain.NewArticleID(uuid.NewV7())
	slug, err := domain.NewSlug("article-" + id.String())
	if err != nil {
		t.Fatal(err)
	}
	userID, _ := domain.NewUserID(uuid.NewV7())
	return domain.NewArticle(id, slug, typeID, levelID, nil, userID, userID, time.Now())
}
