package create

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

type createRecorder struct{ calls []string }

func (recorder *createRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

type createArticleStore struct {
	ports.ArticleStore
	article  domain.Article
	recorder *createRecorder
}

func (store createArticleStore) Create(context.Context, domain.Article) error {
	store.recorder.add("article.create")
	return nil
}

func (store createArticleStore) Update(context.Context, domain.Article) error {
	store.recorder.add("article.update")
	return nil
}

func (store createArticleStore) ByID(context.Context, domain.ArticleID) (domain.Article, error) {
	store.recorder.add("article.by_id")
	return store.article, nil
}

type createVersionStore struct {
	ports.VersionStore
	recorder *createRecorder
	version  domain.Version
}

func (store createVersionStore) Create(context.Context, domain.Version) error {
	store.recorder.add("version.create")
	return nil
}

func (store createVersionStore) ByID(context.Context, domain.VersionID) (domain.Version, error) {
	store.recorder.add("version.by_id")
	return store.version, nil
}

type createAttemptStore struct {
	existing ports.CreationAttempt
	reserved bool
}

func (store createAttemptStore) Reserve(context.Context, ports.CreationAttempt) (bool, error) {
	return store.reserved, nil
}

func (store createAttemptStore) SetResultSnapshot(
	context.Context,
	uuid.UUID,
	uuid.UUID,
	[]byte,
) error {
	return nil
}

func (store createAttemptStore) ByActorAndKey(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (ports.CreationAttempt, error) {
	return store.existing, nil
}

type capturingAttemptStore struct {
	reserved bool
	snapshot []byte
}

func (store *capturingAttemptStore) Reserve(
	context.Context,
	ports.CreationAttempt,
) (bool, error) {
	return store.reserved, nil
}

func (store *capturingAttemptStore) SetResultSnapshot(
	_ context.Context,
	_ uuid.UUID,
	_ uuid.UUID,
	snapshot []byte,
) error {
	store.snapshot = snapshot
	return nil
}

func (store *capturingAttemptStore) ByActorAndKey(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (ports.CreationAttempt, error) {
	return ports.CreationAttempt{}, nil
}

type createCatalogStore struct {
	ports.CatalogStore
	recorder *createRecorder
}

func (store createCatalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	store.recorder.add("article_type.load")
	return domain.ArticleType{}, nil
}

func (store createCatalogStore) ArticleLevelByID(context.Context, domain.ArticleLevelID) (domain.ArticleLevel, error) {
	store.recorder.add("article_level.load")
	return domain.ArticleLevel{}, nil
}

type createReader struct{ recorder *createRecorder }

func (createReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader createReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	reader.recorder.add("authorize.type_level")
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
	}, nil
}

func (reader createReader) ArticleRules(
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

// replayReader grants article.view but denies article.create, so a replay can
// be distinguished from a fresh creation.
type replayReader struct{ recorder *createRecorder }

func (replayReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader replayReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	reader.recorder.add("authorize.type_level")
	return ports.AuthorizationActor{}, nil
}

func (reader replayReader) ArticleRules(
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

type createAudit struct{ recorder *createRecorder }

func (audit createAudit) Append(context.Context, ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	return nil
}

type createTx struct{ recorder *createRecorder }

func (transactions createTx) Within(ctx context.Context, fn func(context.Context) error) error {
	transactions.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		transactions.recorder.add("tx.rollback")
		return err
	}
	transactions.recorder.add("tx.commit")
	return nil
}

type createIDs struct {
	values []uuid.UUID
	index  int
}

func (ids *createIDs) NewUUID() uuid.UUID {
	value := ids.values[ids.index]
	ids.index++
	return value
}

type createClock struct{}

func (createClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func TestExecuteCreatesArticleVersionDraftAndAuditInOneTransaction(t *testing.T) {
	recorder := &createRecorder{}
	ids := &createIDs{values: []uuid.UUID{
		uuid.MustParse("00000000-0000-7000-8000-000000000010"),
		uuid.MustParse("00000000-0000-7000-8000-000000000011"),
	}}
	useCase := New(
		createArticleStore{recorder: recorder},
		createVersionStore{recorder: recorder},
		createCatalogStore{recorder: recorder},
		nil,
		nil,
		authorize.NewChecker(createReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		ids,
		createClock{},
	)

	result, err := useCase.Execute(context.Background(), Command{
		ActorID:        uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tx.begin",
		"article_type.load",
		"article_level.load",
		"authorize.type_level",
		"article.create",
		"version.create",
		"article.update",
		"audit.append",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if result.Article.DraftVersionID() == nil || *result.Article.DraftVersionID() != result.Version.ID() {
		t.Fatal("article draft version was not assigned")
	}
}

func TestExecuteReplaysIdempotentCreation(t *testing.T) {
	recorder := &createRecorder{}
	actorID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	articleID, _ := domain.NewArticleID(
		uuid.MustParse("00000000-0000-7000-8000-000000000010"),
	)
	versionID, _ := domain.NewVersionID(
		uuid.MustParse("00000000-0000-7000-8000-000000000011"),
	)
	actor, _ := domain.NewUserID(actorID)
	slug, _ := domain.NewSlug("article")
	typeID, _ := domain.NewArticleTypeID(
		uuid.MustParse("00000000-0000-7000-8000-000000000002"),
	)
	levelID, _ := domain.NewArticleLevelID(
		uuid.MustParse("00000000-0000-7000-8000-000000000003"),
	)
	title, _ := domain.NewTitle("Title")
	now := createClock{}.Now()
	existingArticle := domain.NewArticle(
		articleID,
		slug,
		typeID,
		levelID,
		nil,
		actor,
		actor,
		now,
	)
	existingVersion, _ := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"content",
		enums.ArticleVersionStatusDraft,
		actor,
		actor,
		now,
	)
	if err := existingArticle.SetDraftVersion(versionID, now); err != nil {
		t.Fatal(err)
	}
	snapshot, err := encodeCreationSnapshot(existingArticle, existingVersion)
	if err != nil {
		t.Fatal(err)
	}
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        actorID,
		Slug:           "article",
		ArticleTypeID:  typeID.UUID(),
		ArticleLevelID: levelID.UUID(),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	ids := &createIDs{values: []uuid.UUID{
		uuid.MustParse("00000000-0000-7000-8000-000000000020"),
		uuid.MustParse("00000000-0000-7000-8000-000000000021"),
		uuid.MustParse("00000000-0000-7000-8000-000000000022"),
	}}
	useCase := New(
		createArticleStore{article: existingArticle, recorder: recorder},
		createVersionStore{recorder: recorder, version: existingVersion},
		createCatalogStore{recorder: recorder},
		nil,
		createAttemptStore{
			reserved: false,
			existing: ports.CreationAttempt{
				ArticleID:      articleID.UUID(),
				VersionID:      versionID.UUID(),
				BodyHash:       creationBodyHash(cmd),
				ResultSnapshot: snapshot,
			},
		},
		authorize.NewChecker(createReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		ids,
		createClock{},
	)

	result, err := useCase.Execute(context.Background(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if result.Article.ID() != articleID || result.Version.ID() != versionID {
		t.Fatal("replay did not return the stored article and version")
	}
	want := []string{
		"tx.begin",
		"article.by_id",
		"article_type.load",
		"authorize.article",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func replayCreationAttempt(
	t *testing.T,
	cmd Command,
) (ports.CreationAttempt, domain.Article, domain.Version) {
	t.Helper()
	actor, _ := domain.NewUserID(cmd.ActorID)
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000010"))
	versionID, _ := domain.NewVersionID(uuid.MustParse("00000000-0000-7000-8000-000000000011"))
	slug, _ := domain.NewSlug("article")
	typeID, _ := domain.NewArticleTypeID(cmd.ArticleTypeID)
	levelID, _ := domain.NewArticleLevelID(cmd.ArticleLevelID)
	title, _ := domain.NewTitle("Title")
	now := createClock{}.Now()
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actor, actor, now)
	version, _ := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc"}`),
		"content",
		enums.ArticleVersionStatusDraft,
		actor,
		actor,
		now,
	)
	if err := article.SetDraftVersion(versionID, now); err != nil {
		t.Fatal(err)
	}
	snapshot, err := encodeCreationSnapshot(article, version)
	if err != nil {
		t.Fatal(err)
	}
	return ports.CreationAttempt{
		ArticleID:      articleID.UUID(),
		VersionID:      versionID.UUID(),
		BodyHash:       creationBodyHash(cmd),
		ResultSnapshot: snapshot,
	}, article, version
}

// A replay is authorized by the current visibility of the stored article, so a
// revoked article.create must not block recovering the original response.
func TestExecuteReplaysWithoutCreatePermission(t *testing.T) {
	recorder := &createRecorder{}
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	attempt, existingArticle, existingVersion := replayCreationAttempt(t, cmd)
	useCase := New(
		createArticleStore{article: existingArticle, recorder: recorder},
		createVersionStore{recorder: recorder, version: existingVersion},
		createCatalogStore{recorder: recorder},
		nil,
		createAttemptStore{reserved: false, existing: attempt},
		authorize.NewChecker(replayReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		&createIDs{values: []uuid.UUID{
			uuid.MustParse("00000000-0000-7000-8000-000000000020"),
			uuid.MustParse("00000000-0000-7000-8000-000000000021"),
			uuid.MustParse("00000000-0000-7000-8000-000000000022"),
		}},
		createClock{},
	)

	result, err := useCase.Execute(context.Background(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if result.Article.ID() != existingArticle.ID() || result.Version.ID() != existingVersion.ID() {
		t.Fatal("replay did not return the stored result")
	}
	want := []string{
		"tx.begin",
		"article.by_id",
		"article_type.load",
		"authorize.article",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

// A denied new creation must roll back the reservation and never write.
func TestExecuteRollsBackReservationWhenCreateDenied(t *testing.T) {
	recorder := &createRecorder{}
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	useCase := New(
		createArticleStore{recorder: recorder},
		createVersionStore{recorder: recorder},
		createCatalogStore{recorder: recorder},
		nil,
		&capturingAttemptStore{reserved: true},
		authorize.NewChecker(replayReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		&createIDs{values: []uuid.UUID{
			uuid.MustParse("00000000-0000-7000-8000-000000000020"),
			uuid.MustParse("00000000-0000-7000-8000-000000000021"),
			uuid.MustParse("00000000-0000-7000-8000-000000000022"),
		}},
		createClock{},
	)

	if _, err := useCase.Execute(context.Background(), cmd); !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("err = %v, want ErrForbidden", err)
	}
	want := []string{
		"tx.begin",
		"article_type.load",
		"article_level.load",
		"authorize.type_level",
		"tx.rollback",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

func TestExecuteRejectsReplayWithoutImmutableSnapshot(t *testing.T) {
	recorder := &createRecorder{}
	actorID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        actorID,
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	ids := &createIDs{values: []uuid.UUID{
		uuid.MustParse("00000000-0000-7000-8000-000000000020"),
		uuid.MustParse("00000000-0000-7000-8000-000000000021"),
		uuid.MustParse("00000000-0000-7000-8000-000000000022"),
	}}
	useCase := New(
		createArticleStore{recorder: recorder},
		createVersionStore{recorder: recorder},
		createCatalogStore{recorder: recorder},
		nil,
		createAttemptStore{
			reserved: false,
			existing: ports.CreationAttempt{
				ArticleID: uuid.MustParse("00000000-0000-7000-8000-000000000010"),
				VersionID: uuid.MustParse("00000000-0000-7000-8000-000000000011"),
				BodyHash:  creationBodyHash(cmd),
			},
		},
		authorize.NewChecker(createReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		ids,
		createClock{},
	)

	if _, err := useCase.Execute(context.Background(), cmd); !errors.Is(
		err,
		ErrIdempotencyResultUnavailable,
	) {
		t.Fatalf("err = %v, want ErrIdempotencyResultUnavailable", err)
	}
}

func TestExecutePersistsImmutableSnapshotForIdempotentCreation(t *testing.T) {
	recorder := &createRecorder{}
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	ids := &createIDs{values: []uuid.UUID{
		uuid.MustParse("00000000-0000-7000-8000-000000000010"),
		uuid.MustParse("00000000-0000-7000-8000-000000000011"),
		uuid.MustParse("00000000-0000-7000-8000-000000000022"),
	}}
	attempts := &capturingAttemptStore{reserved: true}
	useCase := New(
		createArticleStore{recorder: recorder},
		createVersionStore{recorder: recorder},
		createCatalogStore{recorder: recorder},
		nil,
		attempts,
		authorize.NewChecker(createReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		ids,
		createClock{},
	)

	result, err := useCase.Execute(context.Background(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := decodeCreationSnapshot(attempts.snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Version.ID() != result.Version.ID() || stored.Article.ID() != result.Article.ID() {
		t.Fatal("persisted snapshot does not match the creation result")
	}
}

func TestCreationBodyHashIgnoresJSONSerialization(t *testing.T) {
	actorID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	base := Command{
		ActorID:        actorID,
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentText:    "content",
	}
	first := base
	first.ContentJSON = []byte(`{"b":1,"a":{"d":2,"c":3}}`)
	second := base
	second.ContentJSON = []byte("{\n  \"a\": {\"c\": 3, \"d\": 2},\n  \"b\": 1\n}")
	if creationBodyHash(first) != creationBodyHash(second) {
		t.Fatal("equivalent JSON serializations produced different hashes")
	}

	changed := base
	changed.ContentJSON = []byte(`{"b":1,"a":{"c":3,"d":4}}`)
	if creationBodyHash(first) == creationBodyHash(changed) {
		t.Fatal("different content produced the same hash")
	}
	if creationBodyHash(first) == creationBodyHash(second) && creationBodyHash(first) == creationBodyHash(changed) {
		t.Fatal("hash is not sensitive to content")
	}
}

func TestExecuteRejectsIdempotencyConflict(t *testing.T) {
	recorder := &createRecorder{}
	actorID := uuid.MustParse("00000000-0000-7000-8000-000000000001")
	key := uuid.MustParse("00000000-0000-7000-8000-000000000099")
	cmd := Command{
		ActorID:        actorID,
		Slug:           "article",
		ArticleTypeID:  uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		ArticleLevelID: uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		Title:          "Title",
		ContentJSON:    []byte(`{"type":"doc"}`),
		ContentText:    "content",
		IdempotencyKey: &key,
	}
	ids := &createIDs{values: []uuid.UUID{
		uuid.MustParse("00000000-0000-7000-8000-000000000020"),
		uuid.MustParse("00000000-0000-7000-8000-000000000021"),
		uuid.MustParse("00000000-0000-7000-8000-000000000022"),
	}}
	useCase := New(
		createArticleStore{recorder: recorder},
		createVersionStore{recorder: recorder},
		createCatalogStore{recorder: recorder},
		nil,
		createAttemptStore{
			reserved: false,
			existing: ports.CreationAttempt{BodyHash: "different"},
		},
		authorize.NewChecker(createReader{recorder}),
		createAudit{recorder},
		createTx{recorder},
		ids,
		createClock{},
	)

	if _, err := useCase.Execute(context.Background(), cmd); !errors.Is(
		err,
		ErrIdempotencyConflict,
	) {
		t.Fatalf("err = %v, want ErrIdempotencyConflict", err)
	}
}
