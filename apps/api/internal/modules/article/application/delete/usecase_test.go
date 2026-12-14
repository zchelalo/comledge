package delete

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type articleStore struct {
	ports.ArticleStore
	article domain.Article
	err     error
	updated bool
}

func (store *articleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	if store.err != nil {
		return domain.Article{}, store.err
	}
	return store.article, nil
}

func (store *articleStore) Update(_ context.Context, article domain.Article) error {
	store.article = article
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

type auditAppender struct{ err error }

func (appender auditAppender) Append(context.Context, ports.AuditEvent) error {
	return appender.err
}

type permissionReader struct{ granted []string }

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

func (reader permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	_ domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	actor := ports.AuthorizationActor{
		UserID:      userID,
		RoleGlobal:  map[domain.RoleID][]ports.AuthorizationRule{},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser:   map[domain.ArticleLevelID][]ports.AuthorizationRule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
	}
	for _, permission := range reader.granted {
		actor.Global = append(actor.Global, ports.AuthorizationRule{
			Permission: permission,
			Effect:     enums.PermissionEffectAllow,
		})
	}
	return actor, nil
}

type transactionManager struct{}

func (transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.UserID, time.Time) {
	t.Helper()
	now := time.Date(2026, 10, 25, 12, 0, 0, 0, time.UTC)
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	actor, _ := domain.NewUserID(uuid.NewV7())
	slug, _ := domain.NewSlug("delete-me")
	article := domain.RehydrateArticle(
		articleID,
		slug,
		typeID,
		levelID,
		nil,
		actor,
		actor,
		nil,
		nil,
		0,
		now,
		now,
		nil,
		nil,
	)
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now)
	return article, articleType, actor, now
}

func newUseCase(
	t *testing.T,
	article domain.Article,
	articleType domain.ArticleType,
	store *articleStore,
	audit auditAppender,
	granted []string,
	now time.Time,
) *UseCase {
	t.Helper()
	return New(
		store,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{granted: granted}),
		audit,
		transactionManager{},
		fixedClock{now: now},
	)
}

func deleteContextWithLogs(t *testing.T) (context.Context, *observer.ObservedLogs) {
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

func TestExecuteExpectedDenialLogsWarn(t *testing.T) {
	article, articleType, actor, now := fixture(t)
	store := &articleStore{article: article}
	// The article is visible but not deletable, so the denial is not masked as
	// NotFound.
	useCase := newUseCase(
		t,
		article,
		articleType,
		store,
		auditAppender{},
		[]string{permissions.ArticleView},
		now,
	)
	ctx, observed := deleteContextWithLogs(t)

	err := useCase.Execute(ctx, Command{ActorID: actor.UUID(), ArticleID: article.ID().UUID()})
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("err = %v, want authorize.ErrForbidden", err)
	}
	if store.updated {
		t.Fatal("a denied delete must not write")
	}

	entries := observed.FilterMessage("failed to delete article").All()
	if len(entries) != 1 {
		t.Fatalf("failure logs = %d, want 1: %v", len(entries), entries)
	}
	if entries[0].Level != zapcore.WarnLevel {
		t.Fatalf("denial level = %v, want warn", entries[0].Level)
	}
	if entries[0].ContextMap()["stage"] != "delete_article" {
		t.Fatalf("denial fields = %v", entries[0].ContextMap())
	}
}

func TestExecuteMissingArticleLogsWarn(t *testing.T) {
	article, articleType, actor, now := fixture(t)
	store := &articleStore{err: ports.ErrArticleNotFound}
	useCase := newUseCase(
		t,
		article,
		articleType,
		store,
		auditAppender{},
		[]string{permissions.SystemAdmin},
		now,
	)
	ctx, observed := deleteContextWithLogs(t)

	if err := useCase.Execute(
		ctx,
		Command{ActorID: actor.UUID(), ArticleID: article.ID().UUID()},
	); !errors.Is(err, ports.ErrArticleNotFound) {
		t.Fatalf("err = %v", err)
	}

	entries := observed.FilterMessage("failed to delete article").All()
	if len(entries) != 1 || entries[0].Level != zapcore.WarnLevel {
		t.Fatalf("logs = %v, want one warn", entries)
	}
}

func TestExecutePersistenceFailureLogsError(t *testing.T) {
	article, articleType, actor, now := fixture(t)
	store := &articleStore{article: article}
	useCase := newUseCase(
		t,
		article,
		articleType,
		store,
		auditAppender{err: errors.New("audit unavailable")},
		[]string{permissions.SystemAdmin},
		now,
	)
	ctx, observed := deleteContextWithLogs(t)

	if err := useCase.Execute(
		ctx,
		Command{ActorID: actor.UUID(), ArticleID: article.ID().UUID()},
	); err == nil {
		t.Fatal("expected the audit failure to be reported")
	}

	entries := observed.FilterMessage("failed to delete article").All()
	if len(entries) != 1 {
		t.Fatalf("failure logs = %d, want 1: %v", len(entries), entries)
	}
	if entries[0].Level != zapcore.ErrorLevel {
		t.Fatalf("persistence failure level = %v, want error", entries[0].Level)
	}
}

func TestExecuteNoOpLogsDebugWithoutInfo(t *testing.T) {
	article, articleType, actor, now := fixture(t)
	article.SoftDelete(now)
	store := &articleStore{article: article}
	useCase := newUseCase(
		t,
		article,
		articleType,
		store,
		auditAppender{},
		[]string{permissions.SystemAdmin},
		now,
	)
	ctx, observed := deleteContextWithLogs(t)

	if err := useCase.Execute(
		ctx,
		Command{ActorID: actor.UUID(), ArticleID: article.ID().UUID()},
	); err != nil {
		t.Fatal(err)
	}
	if store.updated {
		t.Fatal("a no-op delete must not write")
	}
	if entries := observed.FilterMessage("article deleted").All(); len(entries) != 0 {
		t.Fatalf("a no-op must not emit an Info success log: %v", entries)
	}
	entries := observed.FilterMessage("article delete was a no-op").All()
	if len(entries) != 1 || entries[0].Level != zapcore.DebugLevel {
		t.Fatalf("no-op logs = %v, want one debug", entries)
	}
}
