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

type authorizationReader struct {
	denied       domain.ArticleID
	editable     bool
	articleLoads *int
	scopeLoads   *int
	batchLoads   *int
}

func (reader authorizationReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader authorizationReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader authorizationReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	articleID domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	if reader.articleLoads != nil {
		(*reader.articleLoads)++
	}
	actor := reader.actor(userID)
	if articleID == reader.denied {
		actor.ArticleUser[articleID] = []ports.AuthorizationRule{
			{Permission: permissions.ArticleView, Effect: enums.PermissionEffectDeny},
		}
	}
	return actor, nil
}

func (reader authorizationReader) ScopeRules(
	_ context.Context,
	userID domain.UserID,
) (ports.AuthorizationActor, error) {
	if reader.scopeLoads != nil {
		(*reader.scopeLoads)++
	}
	return reader.actor(userID), nil
}

func (reader authorizationReader) ArticleRulesForArticles(
	_ context.Context,
	_ domain.UserID,
	articleIDs []domain.ArticleID,
	actor ports.AuthorizationActor,
) (ports.AuthorizationActor, error) {
	if reader.batchLoads != nil {
		(*reader.batchLoads)++
	}
	for _, articleID := range articleIDs {
		if articleID == reader.denied {
			actor.ArticleUser[articleID] = []ports.AuthorizationRule{
				{Permission: permissions.ArticleView, Effect: enums.PermissionEffectDeny},
			}
		}
	}
	return actor, nil
}

func (reader authorizationReader) actor(userID domain.UserID) ports.AuthorizationActor {
	actor := ports.AuthorizationActor{
		UserID:      userID,
		Global:      []ports.AuthorizationRule{{Permission: permissions.ArticleView, Effect: enums.PermissionEffectAllow}},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{}, TypeRole: map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser: map[domain.ArticleLevelID][]ports.AuthorizationRule{}, LevelRole: map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
		RoleGlobal: map[domain.RoleID][]ports.AuthorizationRule{},
	}
	if reader.editable {
		actor.Global = append(actor.Global, ports.AuthorizationRule{
			Permission: permissions.ArticleEdit,
			Effect:     enums.PermissionEffectAllow,
		})
	}
	return actor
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
			scopeLoads := 0
			batchLoads := 0
			articleLoads := 0
			store := &listStore{batches: []ports.ArticleListResult{{
				Items: []ports.ArticleListItem{listItem(article, articleType, "Draft")},
			}}}
			useCase := New(
				store,
				authorize.NewChecker(authorizationReader{
					editable:     test.editable,
					scopeLoads:   &scopeLoads,
					batchLoads:   &batchLoads,
					articleLoads: &articleLoads,
				}),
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
			if scopeLoads != 1 || batchLoads != 1 || articleLoads != 0 {
				t.Fatalf(
					"scope loads = %d, batch loads = %d, article loads = %d",
					scopeLoads,
					batchLoads,
					articleLoads,
				)
			}
			if !store.queries[0].AllowAllView || store.queries[0].AllowAllEdit != test.editable {
				t.Fatalf("candidate query=%#v", store.queries[0])
			}
		})
	}
}

func TestExecuteHidesUnpublishedRequiredArticlesFromReaders(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	article := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{{
		Items: []ports.ArticleListItem{draftListItem(article, articleType, "Draft")},
	}}}
	useCase := New(store, authorize.NewChecker(authorizationReader{}))

	result, err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		Limit:   10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 0 {
		t.Fatalf("items=%d, want 0", len(result.Items))
	}
}

func TestExecuteShowsUnpublishedRequiredArticlesToEditors(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	article := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{{
		Items: []ports.ArticleListItem{draftListItem(article, articleType, "Draft")},
	}}}
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{editable: true}),
	)

	result, err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		Limit:   10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("items=%d, want 1", len(result.Items))
	}
}

func TestExecuteShowsPublishedArticlesToReaders(t *testing.T) {
	t.Parallel()

	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	article := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{{
		Items: []ports.ArticleListItem{listItem(article, articleType, "Published")},
	}}}
	useCase := New(store, authorize.NewChecker(authorizationReader{}))

	result, err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		Limit:   10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 {
		t.Fatalf("items=%d, want 1", len(result.Items))
	}
}

func TestExecutePassesOwnedAndContributedCollectionsToStore(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	article := newArticle(t, articleTypeID, articleLevelID)
	actorID := uuid.NewV7()

	for _, collection := range []domain.ArticleCollection{
		domain.ArticleCollectionOwned,
		domain.ArticleCollectionContributed,
	} {
		t.Run(collection.String(), func(t *testing.T) {
			store := &listStore{batches: []ports.ArticleListResult{{
				Items: []ports.ArticleListItem{listItem(article, articleType, "Article")},
			}}}
			useCase := New(
				store,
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
	useCase := New(&listStore{}, authorize.NewChecker(authorizationReader{}))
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
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	scopeLoads := 0
	batchLoads := 0
	store := &listStore{batches: []ports.ArticleListResult{
		{
			Items:      []ports.ArticleListItem{listItem(denied, articleType, "secret")},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, denied.ID().UUID()),
		},
		{Items: []ports.ArticleListItem{listItem(visible, articleType, "visible")}},
	}}
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{
			denied:     denied.ID(),
			scopeLoads: &scopeLoads,
			batchLoads: &batchLoads,
		}),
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
	if scopeLoads != 1 || batchLoads != 2 {
		t.Fatalf("scope loads = %d, batch loads = %d", scopeLoads, batchLoads)
	}
}

func TestExecuteReturnsImmediatePreviousVisiblePage(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(articleTypeID, "guide", "Guide", "", false, false, true, time.Now())
	items := make([]ports.ArticleListItem, 0, 5)
	for _, title := range []string{"farthest-5", "farthest-4", "farthest-3", "nearest-2", "nearest-1"} {
		items = append(items, listItem(
			newArticle(t, articleTypeID, articleLevelID),
			articleType,
			title,
		))
	}
	store := &listStore{batches: []ports.ArticleListResult{{Items: items}}}
	useCase := New(store, authorize.NewChecker(authorizationReader{}))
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
		{Items: []ports.ArticleListItem{listItem(first, articleType, "first")}, NextCursor: continuation},
		{Items: []ports.ArticleListItem{listItem(second, articleType, "second")}},
	}}
	useCase := New(store, authorize.NewChecker(authorizationReader{}))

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

func TestExecuteLoadsScopeOnceAndArticleRulesOncePerBatch(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	first := newArticle(t, articleTypeID, articleLevelID)
	second := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{{Items: []ports.ArticleListItem{
		listItem(first, articleType, "first"),
		listItem(second, articleType, "second"),
	}}}}
	scopeLoads := 0
	batchLoads := 0
	articleLoads := 0
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{
			scopeLoads:   &scopeLoads,
			batchLoads:   &batchLoads,
			articleLoads: &articleLoads,
		}),
	)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID: uuid.NewV7(),
			Limit:   10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(result.Items))
	}
	if scopeLoads != 1 || batchLoads != 1 || articleLoads != 0 {
		t.Fatalf(
			"scope loads = %d, batch loads = %d, article loads = %d",
			scopeLoads,
			batchLoads,
			articleLoads,
		)
	}
}

func TestExecuteReturnsUnavailableAfterBoundedDeniedBatches(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	denied := newArticle(t, articleTypeID, articleLevelID)
	batches := make([]ports.ArticleListResult, 0, emptyPageScanBatches)
	for range emptyPageScanBatches {
		batches = append(batches, ports.ArticleListResult{
			Items:      []ports.ArticleListItem{listItem(denied, articleType, "denied")},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, uuid.NewV7()),
		})
	}
	store := &listStore{batches: batches}
	scopeLoads := 0
	batchLoads := 0
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{
			denied:     denied.ID(),
			scopeLoads: &scopeLoads,
			batchLoads: &batchLoads,
		}),
	)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID: uuid.NewV7(),
			Limit:   10,
		},
	)
	if err != ErrAuthorizationScanLimit {
		t.Fatalf("error=%v want=%v", err, ErrAuthorizationScanLimit)
	}
	if len(result.Items) != 0 || result.NextCursor != "" {
		t.Fatalf("items=%d next=%q", len(result.Items), result.NextCursor)
	}
	if scopeLoads != 1 || batchLoads != emptyPageScanBatches {
		t.Fatalf("scope loads=%d batch loads=%d", scopeLoads, batchLoads)
	}
}

func TestExecuteFindsVisibleArticleAfterNormalScanBudget(t *testing.T) {
	articleTypeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleLevelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	articleType := domain.NewArticleType(
		articleTypeID,
		"guide",
		"Guide",
		"",
		false,
		false,
		true,
		time.Now(),
	)
	denied := newArticle(t, articleTypeID, articleLevelID)
	visible := newArticle(t, articleTypeID, articleLevelID)
	store := &listStore{batches: []ports.ArticleListResult{
		{
			Items:      []ports.ArticleListItem{listItem(denied, articleType, "denied")},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, uuid.NewV7()),
		},
		{
			Items:      []ports.ArticleListItem{listItem(denied, articleType, "denied")},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, uuid.NewV7()),
		},
		{
			Items:      []ports.ArticleListItem{listItem(denied, articleType, "denied")},
			NextCursor: pagination.EncodeDirected(pagination.DirectionNext, uuid.NewV7()),
		},
		{
			Items: []ports.ArticleListItem{listItem(visible, articleType, "visible")},
		},
	}}
	scopeLoads := 0
	batchLoads := 0
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{
			denied:     denied.ID(),
			scopeLoads: &scopeLoads,
			batchLoads: &batchLoads,
		}),
	)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID: uuid.NewV7(),
			Limit:   10,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 1 || result.Items[0].Article.ID() != visible.ID() {
		t.Fatalf("items=%#v", result.Items)
	}
	if scopeLoads != 1 || batchLoads != pageScanBatches+1 {
		t.Fatalf("scope loads=%d batch loads=%d", scopeLoads, batchLoads)
	}
}

func listItem(
	article domain.Article,
	articleType domain.ArticleType,
	title string,
) ports.ArticleListItem {
	versionID, _ := domain.NewVersionID(uuid.NewV7())
	article = domain.RehydrateArticle(
		article.ID(),
		article.Slug(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
		article.SectionID(),
		article.CreatedBy(),
		article.OwnerID(),
		&versionID,
		article.DraftVersionID(),
		article.SortOrder(),
		article.CreatedAt(),
		article.UpdatedAt(),
		article.ArchivedAt(),
		article.DeletedAt(),
	)
	return ports.ArticleListItem{
		Article:     article,
		ArticleType: articleType,
		Title:       title,
	}
}

func draftListItem(
	article domain.Article,
	articleType domain.ArticleType,
	title string,
) ports.ArticleListItem {
	return ports.ArticleListItem{Article: article, ArticleType: articleType, Title: title}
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
