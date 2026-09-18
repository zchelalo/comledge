package create

import (
	"context"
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

type createVersionStore struct {
	ports.VersionStore
	recorder *createRecorder
}

func (store createVersionStore) Create(context.Context, domain.Version) error {
	store.recorder.add("version.create")
	return nil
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

func (createReader) GlobalRules(context.Context, domain.UserID) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (reader createReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	reader.recorder.add("authorize.type_level")
	return authorize.Actor{
		Global: []authorize.Rule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
	}, nil
}

func (createReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	return authorize.Actor{}, nil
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
		"article_type.load",
		"article_level.load",
		"authorize.type_level",
		"tx.begin",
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
