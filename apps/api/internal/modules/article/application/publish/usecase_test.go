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
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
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
	created  *domain.Version
	updated  *domain.Version
	next     int
}

func (store *publishVersionStore) ByIDForUpdate(context.Context, domain.VersionID) (domain.Version, error) {
	store.recorder.add("version.lock")
	return store.version, nil
}

func (store *publishVersionStore) Update(_ context.Context, version domain.Version) error {
	store.recorder.add("version.update")
	store.updated = &version
	return nil
}

func (store *publishVersionStore) Create(_ context.Context, version domain.Version) error {
	store.recorder.add("version.create")
	store.created = &version
	return nil
}

func (store *publishVersionStore) NextVersionNumber(context.Context, domain.ArticleID) (int, error) {
	store.recorder.add("version.next_number")
	return store.next, nil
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

func (publishReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (publishReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader publishReader) ArticleRules(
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

type publishScopedReader struct {
	recorder *publishRecorder
	allowed  []string
}

func (publishScopedReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (publishScopedReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader publishScopedReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	reader.recorder.add("authorize.article")
	rules := make([]ports.AuthorizationRule, 0, len(reader.allowed))
	for _, permission := range reader.allowed {
		rules = append(rules, ports.AuthorizationRule{Permission: permission, Effect: enums.PermissionEffectAllow})
	}
	return ports.AuthorizationActor{Global: rules}, nil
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

type publishIDs struct{ id uuid.UUID }

func (ids publishIDs) NewUUID() uuid.UUID {
	if ids.id != uuid.Nil() {
		return ids.id
	}
	return uuid.NewV7()
}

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
		&publishVersionStore{recorder: recorder, version: version},
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		audit,
		publishTx{recorder},
		publishIDs{},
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

func TestExecuteCreatesAndPublishesVersionWithoutDraft(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	publishedID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	newID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000006"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0).UTC()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	published, err := domain.NewVersion(
		publishedID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"old content",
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
	store := &publishVersionStore{recorder: recorder, version: published, next: 2}
	audit := &publishAudit{recorder: recorder}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		audit,
		publishTx{recorder},
		publishIDs{id: newID.UUID()},
		publishClock{},
	)
	contentJSON := []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`)
	base := publishedID.UUID()
	baseRevision := published.Revision()

	result, err := useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   contentJSON,
		ContentText:   "new content",
		HasContent:    true,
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
		"authorize.article",
		"version.lock",
		"version.next_number",
		"version.create",
		"article.update",
		"audit.append",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if store.created == nil || store.created.ID() != newID {
		t.Fatal("a new version was not created")
	}
	if result.Version.Status() != enums.ArticleVersionStatusPublished || result.Version.PublishedAt() == nil {
		t.Fatal("new version was not published")
	}
	if result.Version.Title().String() != "New title" ||
		string(result.Version.ContentJSON()) != string(contentJSON) ||
		result.Version.ContentText() != "new content" {
		t.Fatal("published version does not carry the submitted content")
	}
	if result.Article.DraftVersionID() != nil || result.Article.PublishedVersionID() == nil ||
		*result.Article.PublishedVersionID() != newID {
		t.Fatal("article did not select the new published version")
	}
	if audit.event.Action != "article.published" {
		t.Fatalf("unexpected audit event: %+v", audit.event)
	}
}

func TestExecuteUpdatesDraftContentBeforePublishing(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0).UTC()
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
		"old content",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	store := &publishVersionStore{recorder: recorder, version: version}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
		publishClock{},
	)
	contentJSON := []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`)
	base := versionID.UUID()
	baseRevision := version.Revision()

	result, err := useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "Edited title",
		ContentJSON:   contentJSON,
		ContentText:   "edited content",
		HasContent:    true,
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
	if store.updated == nil || store.updated.ContentText() != "edited content" ||
		store.updated.Title().String() != "Edited title" {
		t.Fatal("draft was not updated with the submitted content")
	}
	if result.Version.ContentText() != "edited content" || result.Version.Status() != enums.ArticleVersionStatusPublished {
		t.Fatal("result does not expose the published edited version")
	}
}

func TestExecutePublishesDraftWithoutContentForPublisherWithoutEdit(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0).UTC()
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
		"content",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		&publishVersionStore{recorder: recorder, version: version},
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishScopedReader{
			recorder: recorder,
			allowed:  []string{permissions.ArticleView, permissions.ArticlePublish},
		}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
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
	if result.Version.Status() != enums.ArticleVersionStatusPublished {
		t.Fatal("existing draft was not published")
	}
}

func TestExecuteForbidsPublishingOthersDraft(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	ownerID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000009"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0).UTC()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, ownerID, ownerID, now)
	if err := article.SetDraftVersion(versionID, now); err != nil {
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
		ownerID,
		ownerID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		&publishVersionStore{recorder: recorder, version: version},
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishScopedReader{
			recorder: recorder,
			allowed:  []string{permissions.ArticleView},
		}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
		publishClock{},
	)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:   actorID.UUID(),
		ArticleID: articleID.UUID(),
	})
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, authorize.ErrForbidden)
	}
}

func TestExecuteForbidsContentPublishWithoutEdit(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	publishedID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Old title")
	now := time.Unix(0, 0).UTC()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	published, err := domain.NewVersion(
		publishedID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"old content",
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
	store := &publishVersionStore{recorder: recorder, next: 2}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishScopedReader{
			recorder: recorder,
			allowed:  []string{permissions.ArticleView, permissions.ArticlePublish},
		}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{id: uuid.MustParse("00000000-0000-7000-8000-000000000006")},
		publishClock{},
	)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:     actorID.UUID(),
		ArticleID:   articleID.UUID(),
		Title:       "New title",
		ContentJSON: []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`),
		ContentText: "new content",
		HasContent:  true,
	})
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, authorize.ErrForbidden)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"authorize.article",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if store.created != nil || store.updated != nil {
		t.Fatal("content was written without article.edit")
	}
}

func TestExecuteRejectsStaleContentPublish(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	staleID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000009"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0).UTC()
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
		"content",
		enums.ArticleVersionStatusDraft,
		actorID,
		actorID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	store := &publishVersionStore{recorder: recorder, version: version}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
		publishClock{},
	)
	stale := staleID.UUID()
	baseRevision := version.Revision()

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`),
		ContentText:   "new content",
		HasContent:    true,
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
		"authorize.article",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if store.updated != nil {
		t.Fatal("stale publish updated the draft")
	}
}

func TestExecuteRejectsStaleRevisionOnSameDraft(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0).UTC()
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
		"content",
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
	store := &publishVersionStore{recorder: recorder, version: version}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
		publishClock{},
	)
	base := versionID.UUID()
	staleRevision := int64(0)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "New title",
		ContentJSON:   []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`),
		ContentText:   "new content",
		HasContent:    true,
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
		"authorize.article",
		"version.lock",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if store.updated != nil {
		t.Fatal("stale publish updated the draft")
	}
}

func TestExecuteRejectsStaleRevisionAfterConcurrentPublish(t *testing.T) {
	recorder := &publishRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	publishedID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("article")
	title, _ := domain.NewTitle("Title")
	now := time.Unix(0, 0).UTC()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, now)
	published, err := domain.NewVersion(
		publishedID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"published content",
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
	store := &publishVersionStore{recorder: recorder, version: published, next: 2}
	useCase := New(
		publishArticleStore{recorder: recorder, article: article},
		store,
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		&publishAudit{recorder: recorder},
		publishTx{recorder},
		publishIDs{},
		publishClock{},
	)
	base := publishedID.UUID()
	staleRevision := int64(0)

	_, err = useCase.Execute(context.Background(), Command{
		ActorID:       actorID.UUID(),
		ArticleID:     articleID.UUID(),
		Title:         "Stale title",
		ContentJSON:   []byte(`{"type":"doc","content":[{"type":"paragraph"}]}`),
		ContentText:   "stale content",
		HasContent:    true,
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
		"authorize.article",
		"version.lock",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if store.created != nil {
		t.Fatal("stale publish created a version")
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
		nil,
		publishCatalogStore{recorder: recorder},
		authorize.NewChecker(publishReader{recorder}),
		nil,
		publishTx{recorder},
		publishIDs{},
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
