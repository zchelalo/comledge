package edit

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
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type editRecorder struct{ calls []string }

func (recorder *editRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

type editArticleStore struct {
	ports.ArticleStore
	recorder *editRecorder
	article  domain.Article
}

func (store editArticleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	store.recorder.add("article.lock")
	return store.article, nil
}

func (store editArticleStore) Update(context.Context, domain.Article) error {
	store.recorder.add("article.update")
	return nil
}

type editVersionStore struct {
	ports.VersionStore
	recorder *editRecorder
	version  domain.Version
}

func (store editVersionStore) ByIDForUpdate(context.Context, domain.VersionID) (domain.Version, error) {
	store.recorder.add("version.lock")
	return store.version, nil
}

func (store editVersionStore) Update(context.Context, domain.Version) error {
	store.recorder.add("version.update")
	return nil
}

type editCatalogStore struct {
	ports.CatalogStore
	recorder *editRecorder
}

func (store editCatalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	store.recorder.add("article_type.load")
	return domain.ArticleType{}, nil
}

type editReader struct{ recorder *editRecorder }

func (editReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (editReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader editReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	reader.recorder.add("authorize.article")
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type editAudit struct{ recorder *editRecorder }

func (audit editAudit) Append(context.Context, ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	return nil
}

type editTx struct{ recorder *editRecorder }

func (transactions editTx) Within(ctx context.Context, fn func(context.Context) error) error {
	transactions.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		transactions.recorder.add("tx.rollback")
		return err
	}
	transactions.recorder.add("tx.commit")
	return nil
}

type editClock struct{}

func (editClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func TestExecuteLocksExistingDraftBeforeUpdatingAndAuditing(t *testing.T) {
	recorder := &editRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	if err := article.SetDraftVersion(versionID, now); err != nil {
		t.Fatal(err)
	}
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"old",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	useCase := New(
		editArticleStore{recorder: recorder, article: article},
		editVersionStore{recorder: recorder, version: version},
		nil,
		editCatalogStore{recorder: recorder},
		authorize.NewChecker(editReader{recorder}),
		editAudit{recorder},
		editTx{recorder},
		nil,
		editClock{},
	)

	base := versionID.UUID()
	baseRevision := version.Revision()
	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc"}`),
		ContentText:   "new",
		BaseVersionID: &base,
		BaseRevision:  &baseRevision,
	})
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
}

func TestExecuteRejectsStaleBaseVersion(t *testing.T) {
	recorder := &editRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	staleID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000009"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	if err := article.SetDraftVersion(versionID, now); err != nil {
		t.Fatal(err)
	}
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"old",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	useCase := New(
		editArticleStore{recorder: recorder, article: article},
		editVersionStore{recorder: recorder, version: version},
		nil,
		editCatalogStore{recorder: recorder},
		authorize.NewChecker(editReader{recorder}),
		editAudit{recorder},
		editTx{recorder},
		nil,
		editClock{},
	)
	stale := staleID.UUID()
	baseRevision := version.Revision()

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc"}`),
		ContentText:   "new",
		BaseVersionID: &stale,
		BaseRevision:  &baseRevision,
	})
	if !errors.Is(err, apperror.New(apperror.Conflict, "version_conflict", "")) {
		t.Fatalf("error = %v, want version_conflict", err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteRejectsStaleRevisionWithoutDraft(t *testing.T) {
	recorder := &editRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	publishedID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	published, err := domain.NewVersion(
		publishedID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"published",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err = published.Publish(now); err != nil {
		t.Fatal(err)
	}
	if err = article.PublishVersion(published, now); err != nil {
		t.Fatal(err)
	}
	useCase := New(
		editArticleStore{recorder: recorder, article: article},
		editVersionStore{recorder: recorder, version: published},
		nil,
		editCatalogStore{recorder: recorder},
		authorize.NewChecker(editReader{recorder}),
		editAudit{recorder},
		editTx{recorder},
		nil,
		editClock{},
	)
	base := publishedID.UUID()
	staleRevision := int64(0)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc"}`),
		ContentText:   "new",
		BaseVersionID: &base,
		BaseRevision:  &staleRevision,
	})
	if !errors.Is(err, apperror.New(apperror.Conflict, "version_conflict", "")) {
		t.Fatalf("error = %v, want version_conflict", err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"version.lock",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteRejectsStaleRevisionOnSameDraft(t *testing.T) {
	recorder := &editRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	if err := article.SetDraftVersion(versionID, now); err != nil {
		t.Fatal(err)
	}
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"old",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err = version.UpdateContent(title, []byte(`{"type":"doc"}`), "changed", actorID, now); err != nil {
		t.Fatal(err)
	}
	useCase := New(
		editArticleStore{recorder: recorder, article: article},
		editVersionStore{recorder: recorder, version: version},
		nil,
		editCatalogStore{recorder: recorder},
		authorize.NewChecker(editReader{recorder}),
		editAudit{recorder},
		editTx{recorder},
		nil,
		editClock{},
	)
	base := versionID.UUID()
	staleRevision := int64(0)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc"}`),
		ContentText:   "new",
		BaseVersionID: &base,
		BaseRevision:  &staleRevision,
	})
	if !errors.Is(err, apperror.New(apperror.Conflict, "version_conflict", "")) {
		t.Fatalf("error = %v, want version_conflict", err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"version.lock",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}
