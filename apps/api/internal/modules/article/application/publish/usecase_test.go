package publish

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type publishRecorder struct{ calls []string }

func (recorder *publishRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

type publishArticleStore struct {
	ports.ArticleStore
	recorder *publishRecorder
	article  domain.Article
}

func (store publishArticleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	store.recorder.add("article.lock")
	return store.article, nil
}

func (store publishArticleStore) Update(context.Context, domain.Article) error {
	store.recorder.add("article.update")
	return nil
}

type publishVersionStore struct {
	ports.VersionStore
	recorder *publishRecorder
	version  domain.Version
}

func (store publishVersionStore) ByIDForUpdate(context.Context, domain.VersionID) (domain.Version, error) {
	store.recorder.add("version.lock")
	return store.version, nil
}

func (store publishVersionStore) Update(context.Context, domain.Version) error {
	store.recorder.add("version.update")
	return nil
}

type publishCatalogStore struct {
	ports.CatalogStore
	recorder *publishRecorder
}

func (store publishCatalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	store.recorder.add("article_type.load")
	return domain.ArticleType{}, nil
}

type publishReader struct{ recorder *publishRecorder }

func (publishReader) GlobalRules(context.Context, domain.UserID) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (publishReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (reader publishReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	reader.recorder.add("authorize.article")
	return authorize.Actor{
		Global: []authorize.Rule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type publishAudit struct {
	recorder *publishRecorder
	event    ports.AuditEvent
}

func (audit *publishAudit) Append(_ context.Context, event ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	audit.event = event
	return nil
}

type publishTx struct{ recorder *publishRecorder }

func (transactions publishTx) Within(ctx context.Context, fn func(context.Context) error) error {
	transactions.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		transactions.recorder.add("tx.rollback")
		return err
	}
	transactions.recorder.add("tx.commit")
	return nil
}

type publishClock struct{}

func (publishClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func TestExecutePublishesDraftInsideTransaction(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	createdAt := time.Unix(0, 0).UTC()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, createdAt)
	if err := article.SetDraftVersion(versionID, createdAt); err != nil {
		t.Fatal(err)
	}
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"content",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		createdAt,
	)
	if err != nil {
		t.Fatal(err)
	}
	audit := &publishAudit{recorder: recorder}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		publishVersionStore{recorder: recorder, version: version},
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		audit,
		publishTx{recorder},
		publishClock{},
	)

	result, err := useCase.Execute(context.Background(), Command{ActorID: actorID.UUID(), ArticleID: articleID.UUID()})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"version.lock",
		"version.update",
		"article.update",
		"audit.append",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if result.Version.Status() != enums.ArticleVersionStatusPublished || result.Version.PublishedAt() == nil {
		t.Fatal("version was not published")
	}
	if result.Article.DraftVersionID() != nil || result.Article.PublishedVersionID() == nil ||
		*result.Article.PublishedVersionID() != versionID {
		t.Fatal("article did not promote its draft version")
	}
	if audit.event.Action != "article.published" || audit.event.EntityID == nil ||
		*audit.event.EntityID != articleID.UUID() {
		t.Fatalf("unexpected audit event: %+v", audit.event)
	}
}

func TestExecuteRollsBackWhenArticleHasNoDraft(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, time.Unix(0, 0))
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		nil,
		publishTx{recorder},
		publishClock{},
	)

	_, err := useCase.Execute(context.Background(), Command{ActorID: actorID.UUID(), ArticleID: articleID.UUID()})
	if !errors.Is(err, domain.ErrVersionNotPublishable) {
		t.Fatalf("error = %v, want %v", err, domain.ErrVersionNotPublishable)
	}
	want := []string{"tx.begin", "article.lock", "article_type.load", "authorize.article", "tx.rollback"}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}
