package removeuserpermission

import (
	"context"
	"encoding/json"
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

type orderRecorder struct {
	calls []string
}

func (recorder *orderRecorder) add(call string) {
	recorder.calls = append(recorder.calls, call)
}

type orderedArticleStore struct {
	ports.ArticleStore
	recorder *orderRecorder
	article  domain.Article
}

func (store orderedArticleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	store.recorder.add("article.lock")
	return store.article, nil
}

type orderedCatalogStore struct {
	ports.CatalogStore
	recorder *orderRecorder
}

func (store orderedCatalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	store.recorder.add("article_type.load")
	return domain.ArticleType{}, nil
}

type orderedReader struct {
	recorder *orderRecorder
}

func (orderedReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (orderedReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader orderedReader) ArticleRules(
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

type orderedPermissionStore struct {
	ports.PermissionStore
	recorder *orderRecorder
	changed  bool
}

func (store orderedPermissionStore) RemoveUserPermission(
	context.Context,
	domain.ArticleID,
	domain.UserID,
	domain.PermissionID,
) (bool, error) {
	store.recorder.add("permission.remove")
	return store.changed, nil
}

type orderedAuditStore struct {
	recorder *orderRecorder
	event    ports.AuditEvent
	calls    int
}

func (audit *orderedAuditStore) Append(_ context.Context, event ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	audit.event = event
	audit.calls++
	return nil
}

type orderedTransactionManager struct {
	recorder *orderRecorder
}

func (manager orderedTransactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		manager.recorder.add("tx.rollback")
		return err
	}
	manager.recorder.add("tx.commit")
	return nil
}

func newOrderedFixture(changed bool) (*UseCase, *orderRecorder, *orderedAuditStore, Command) {
	recorder := &orderRecorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, time.Unix(0, 0))
	audit := &orderedAuditStore{recorder: recorder}
	useCase := New(
		orderedArticleStore{recorder: recorder, article: article},
		orderedCatalogStore{recorder: recorder},
		orderedPermissionStore{recorder: recorder, changed: changed},
		removePermissionRefs{},
		authorize.NewChecker(orderedReader{recorder: recorder}),
		audit,
		orderedTransactionManager{recorder: recorder},
		removeClock{},
	)
	return useCase, recorder, audit, Command{
		ActorID:      actorID.UUID(),
		ArticleID:    articleID.UUID(),
		UserID:       uuid.MustParse("00000000-0000-7000-8000-000000000005"),
		PermissionID: uuid.MustParse("00000000-0000-7000-8000-000000000006"),
	}
}

func TestExecuteOrdersRemovalAndAuditInsideTransaction(t *testing.T) {
	useCase, recorder, audit, command := newOrderedFixture(true)

	if err := useCase.Execute(context.Background(), command); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"permission.remove",
		"audit.append",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if audit.event.Action != "article.user_permission_removed" || audit.event.EntityType != "article" {
		t.Fatalf("unexpected audit event: %+v", audit.event)
	}
	if audit.event.EntityID == nil || *audit.event.EntityID != command.ArticleID {
		t.Fatalf("entity ID = %v, want %v", audit.event.EntityID, command.ArticleID)
	}
	if audit.event.ActorID.UUID() != command.ActorID || !audit.event.CreatedAt.Equal(time.Unix(0, 0)) {
		t.Fatalf("unexpected audit actor/time: actor=%v created_at=%v", audit.event.ActorID, audit.event.CreatedAt)
	}
	var metadata struct {
		PermissionKey string    `json:"permission_key"`
		TargetID      uuid.UUID `json:"target_id"`
	}
	if err := json.Unmarshal(audit.event.Metadata, &metadata); err != nil {
		t.Fatal(err)
	}
	if metadata.PermissionKey != permissions.ArticleManagePermissions || metadata.TargetID != command.UserID {
		t.Fatalf("metadata = %+v", metadata)
	}
}

func TestExecuteOrdersNoOpWithoutAudit(t *testing.T) {
	useCase, recorder, audit, command := newOrderedFixture(false)

	if err := useCase.Execute(context.Background(), command); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"permission.remove",
		"tx.commit",
	}
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}
