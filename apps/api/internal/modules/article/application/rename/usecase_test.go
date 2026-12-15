package rename

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestExecuteChangesOnlySlugWithoutVersionMutation(t *testing.T) {
	fixture := newFixture(t)
	useCase := fixture.useCase(t)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "Old title",
			Slug:                 "new-slug",
			BaseVersionID:        ptr(fixture.draft.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(1)),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Article.Slug().String() != "new-slug" {
		t.Fatalf("slug = %q", result.Article.Slug().String())
	}
	if result.Article.MetadataRevision() != 2 {
		t.Fatalf("metadata revision = %d, want 2", result.Article.MetadataRevision())
	}
	if fixture.versions.updated {
		t.Fatal("slug-only rename mutated the version")
	}
	if !fixture.articles.updated {
		t.Fatal("article was not persisted")
	}
	if fixture.audit.event.Action != "article.renamed" {
		t.Fatalf("audit action = %q", fixture.audit.event.Action)
	}
}

func TestExecuteRejectsStaleMetadataRevision(t *testing.T) {
	fixture := newFixture(t)
	useCase := fixture.useCase(t)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "Old title",
			Slug:                 "new-slug",
			BaseVersionID:        ptr(fixture.draft.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(0)),
		},
	)
	if !errors.Is(err, errIdentityConflict) {
		t.Fatalf("error = %v, want errIdentityConflict", err)
	}
	if fixture.articles.updated || fixture.versions.updated {
		t.Fatal("stale metadata produced a write")
	}
}

func TestExecuteTitleChangeOnPublishedCreatesDraft(t *testing.T) {
	fixture := newFixture(t)
	fixture.article = fixture.publishedArticle
	fixture.versions.source = fixture.published
	useCase := fixture.useCase(t)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "New title",
			Slug:                 "old-slug",
			BaseVersionID:        ptr(fixture.published.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(0)),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Version.Status() != enums.ArticleVersionStatusDraft {
		t.Fatalf("version status = %s", result.Version.Status())
	}
	if result.Version.Title().String() != "New title" {
		t.Fatalf("title = %q", result.Version.Title().String())
	}
	if result.Version.ContentText() != "Published content" {
		t.Fatalf("content text = %q", result.Version.ContentText())
	}
	if !fixture.versions.created {
		t.Fatal("new draft was not created")
	}
	if result.Article.DraftVersionID() == nil {
		t.Fatal("article draft reference was not set")
	}
}

type fixture struct {
	actor            domain.UserID
	article          domain.Article
	publishedArticle domain.Article
	draft            domain.Version
	published        domain.Version
	articles         *articleStore
	versions         *versionStore
	catalog          *catalogStore
	audit            *auditAppender
	ids              fixedIDs
	now              time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	now := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	articleID := domain.ArticleID{}
	articleID, _ = domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	actor, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	draftID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	publishedID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000006"))
	slug, _ := domain.NewSlug("old-slug")
	title, _ := domain.NewTitle("Old title")
	publishedTitle, _ := domain.NewTitle("Published title")
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", true, true, true, now)
	draft, _ := domain.RehydrateVersion(
		draftID, articleID, 1, 1, title, []byte(`{"type":"doc"}`), "Draft content",
		enums.ArticleVersionStatusDraft, actor, actor, now, now, nil, nil,
	)
	published, _ := domain.RehydrateVersion(
		publishedID, articleID, 1, 1, publishedTitle, []byte(`{"type":"doc"}`), "Published content",
		enums.ArticleVersionStatusPublished, actor, actor, now, now, &now, nil,
	)
	article := domain.RehydrateArticleWithMetadata(
		articleID, slug, typeID, levelID, nil, actor, actor, nil, &draftID,
		0, 1, now, now, nil, nil,
	)
	publishedArticle := domain.RehydrateArticleWithMetadata(
		articleID, slug, typeID, levelID, nil, actor, actor, &publishedID, nil,
		0, 0, now, now, nil, nil,
	)
	return fixture{
		actor:            actor,
		article:          article,
		publishedArticle: publishedArticle,
		draft:            draft,
		published:        published,
		articles:         &articleStore{article: article},
		versions:         &versionStore{source: draft},
		catalog:          &catalogStore{articleType: articleType},
		audit:            &auditAppender{},
		ids:              fixedIDs{},
		now:              now,
	}
}

func (f fixture) useCase(t *testing.T) *UseCase {
	t.Helper()
	f.articles.article = f.article
	f.versions.source = f.draft
	if f.article.DraftVersionID() == nil {
		f.versions.source = f.published
	}
	return New(
		f.articles,
		f.versions,
		f.catalog,
		authorize.NewChecker(permissionReader{}),
		f.audit,
		transactionManager{},
		f.ids,
		fixedClock{now: f.now},
	)
}

type articleStore struct {
	ports.ArticleStore
	article domain.Article
	updated bool
}

func (store *articleStore) ByIDForUpdate(
	context.Context,
	domain.ArticleID,
) (domain.Article, error) {
	return store.article, nil
}

func (store *articleStore) Update(_ context.Context, article domain.Article) error {
	store.article = article
	store.updated = true
	return nil
}

type versionStore struct {
	ports.VersionStore
	source  domain.Version
	created bool
	updated bool
}

func (store *versionStore) ByIDForUpdate(
	context.Context,
	domain.VersionID,
) (domain.Version, error) {
	return store.source, nil
}

func (store *versionStore) NextVersionNumber(context.Context, domain.ArticleID) (int, error) {
	return 2, nil
}

func (store *versionStore) Create(_ context.Context, version domain.Version) error {
	store.source = version
	store.created = true
	return nil
}

func (store *versionStore) Update(_ context.Context, version domain.Version) error {
	store.source = version
	store.updated = true
	return nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(
	context.Context,
	domain.ArticleTypeID,
) (domain.ArticleType, error) {
	return store.articleType, nil
}

type auditAppender struct {
	event ports.AuditEvent
}

func (appender *auditAppender) Append(_ context.Context, event ports.AuditEvent) error {
	appender.event = event
	return nil
}

type permissionReader struct{}

func (permissionReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	_ domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		UserID:      userID,
		Global:      []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
		RoleGlobal:  map[domain.RoleID][]ports.AuthorizationRule{},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser:   map[domain.ArticleLevelID][]ports.AuthorizationRule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type transactionManager struct{}

func (transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedIDs struct{}

func (fixedIDs) NewUUID() uuid.UUID {
	return uuid.MustParse("00000000-0000-7000-8000-000000000099")
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func ptr[T any](value T) *T { return &value }

func TestExecuteNoOpLogsDebugWithoutInfo(t *testing.T) {
	fixture := newFixture(t)
	useCase := fixture.useCase(t)
	ctx, observed := renameContextWithLogs(t)

	result, err := useCase.Execute(
		ctx,
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "Old title",
			Slug:                 "old-slug",
			BaseVersionID:        ptr(fixture.draft.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(1)),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.Article.ID() != fixture.article.ID() {
		t.Fatalf("article = %s", result.Article.ID().String())
	}
	if fixture.articles.updated || fixture.versions.updated || fixture.versions.created {
		t.Fatal("a no-op rename must not write")
	}
	if fixture.audit.event.Action != "" {
		t.Fatalf("a no-op rename must not audit: %q", fixture.audit.event.Action)
	}
	if entries := observed.FilterMessage("article identity updated").All(); len(entries) != 0 {
		t.Fatalf("a no-op must not emit an Info success log: %v", entries)
	}
	entries := observed.FilterMessage("article rename was a no-op").All()
	if len(entries) != 1 {
		t.Fatalf("no-op logs = %d, want 1: %v", len(entries), entries)
	}
	if entries[0].Level != zapcore.DebugLevel {
		t.Fatalf("no-op level = %v", entries[0].Level)
	}
	if entries[0].ContextMap()["stage"] != "rename_article_noop" {
		t.Fatalf("no-op fields = %v", entries[0].ContextMap())
	}
}

func TestExecuteChangeLogsInfoWithoutNoOp(t *testing.T) {
	fixture := newFixture(t)
	useCase := fixture.useCase(t)
	ctx, observed := renameContextWithLogs(t)

	if _, err := useCase.Execute(
		ctx,
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "Old title",
			Slug:                 "new-slug",
			BaseVersionID:        ptr(fixture.draft.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(1)),
		},
	); err != nil {
		t.Fatal(err)
	}
	if entries := observed.FilterMessage("article rename was a no-op").All(); len(entries) != 0 {
		t.Fatalf("a real change must not log a no-op: %v", entries)
	}
	entries := observed.FilterMessage("article identity updated").All()
	if len(entries) != 1 {
		t.Fatalf("success logs = %d, want 1: %v", len(entries), entries)
	}
	if entries[0].Level != zapcore.InfoLevel {
		t.Fatalf("success level = %v", entries[0].Level)
	}
}

func renameContextWithLogs(t *testing.T) (context.Context, *observer.ObservedLogs) {
	t.Helper()
	core, observed := observer.New(zapcore.DebugLevel)
	var ctx context.Context
	capture := middleware.New(zap.New(core), "").InjectLogger(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			ctx = r.Context()
		}),
	)
	capture.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if ctx == nil {
		t.Fatal("logger context was not captured")
	}
	return ctx, observed
}

func TestExecuteRejectsBlankTitleAsInvalidArgument(t *testing.T) {
	fixture := newFixture(t)
	useCase := fixture.useCase(t)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:              fixture.actor.UUID(),
			ArticleID:            fixture.article.ID().UUID(),
			Title:                "   ",
			Slug:                 "old-slug",
			BaseVersionID:        ptr(fixture.draft.ID().UUID()),
			BaseRevision:         ptr(int64(1)),
			BaseMetadataRevision: ptr(int64(1)),
		},
	)
	if !apperror.IsExpected(err) {
		t.Fatalf("error = %v, want an expected app error", err)
	}
	if !errors.Is(err, domain.ErrInvalidTitle) {
		t.Fatalf("error = %v, want ErrInvalidTitle cause", err)
	}
}
