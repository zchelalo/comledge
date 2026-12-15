package setuserpermission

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

type recorder struct{ calls []string }

func (recorder *recorder) add(call string) { recorder.calls = append(recorder.calls, call) }
func (recorder *recorder) assert(t *testing.T, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

type permissionRefs struct {
	recorder *recorder
	key      string
}

func (refs permissionRefs) KeyByID(context.Context, domain.PermissionID) (string, error) {
	refs.recorder.add("permission.load")
	return refs.key, nil
}

type articleStore struct {
	ports.ArticleStore
	recorder *recorder
	article  domain.Article
}

func (store articleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	store.recorder.add("article.lock")
	return store.article, nil
}

type catalogStore struct {
	ports.CatalogStore
	recorder *recorder
}

func (store catalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	store.recorder.add("article_type.load")
	return domain.ArticleType{}, nil
}

type authReader struct{ recorder *recorder }

func (authReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (authReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader authReader) ArticleRules(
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

type userReferences struct{ recorder *recorder }

func (refs userReferences) Lock(context.Context, domain.UserID) error {
	refs.recorder.add("user.lock")
	return nil
}

type permissionStore struct {
	ports.PermissionStore
	recorder *recorder
	changed  bool
}

func (store permissionStore) SetUserPermission(context.Context, domain.UserPermission) (bool, error) {
	store.recorder.add("permission.set")
	return store.changed, nil
}

type auditStore struct {
	recorder *recorder
	calls    int
}

func (audit *auditStore) Append(context.Context, ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	audit.calls++
	return nil
}

type transactionManager struct{ recorder *recorder }

func (manager transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		manager.recorder.add("tx.rollback")
		return err
	}
	manager.recorder.add("tx.commit")
	return nil
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Unix(1_700_000_000, 0).UTC() }

func newFixture(changed bool, key string) (*UseCase, *recorder, *auditStore, Command) {
	recorder := &recorder{}
	actorID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, actorID, actorID, time.Unix(0, 0))
	audit := &auditStore{recorder: recorder}
	useCase := New(
		articleStore{recorder: recorder, article: article},
		catalogStore{recorder: recorder},
		permissionStore{recorder: recorder, changed: changed},
		permissionRefs{recorder: recorder, key: key},
		userReferences{recorder},
		authorize.NewChecker(authReader{recorder}),
		audit,
		transactionManager{recorder},
		fixedClock{},
	)
	return useCase, recorder, audit, Command{
		ActorID:      actorID.UUID(),
		ArticleID:    articleID.UUID(),
		UserID:       uuid.MustParse("00000000-0000-7000-8000-000000000005"),
		PermissionID: uuid.MustParse("00000000-0000-7000-8000-000000000006"),
		Effect:       enums.PermissionEffectAllow,
	}
}

func TestExecuteLocksAuthorizesSetsAndAudits(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(true, permissions.ArticleManagePermissions)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"permission.load",
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"user.lock",
		"permission.set",
		"audit.append",
		"tx.commit",
	)
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
}

func TestExecuteNoOpDoesNotAudit(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(false, permissions.ArticleManagePermissions)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"permission.load",
		"tx.begin",
		"article.lock",
		"article_type.load",
		"authorize.article",
		"user.lock",
		"permission.set",
		"tx.commit",
	)
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteRejectsPermissionOutsideArticleScope(t *testing.T) {
	useCase, recorder, _, cmd := newFixture(true, permissions.UserManage)
	if err := useCase.Execute(context.Background(), cmd); err != apperror.ErrInvalidPermissionScope {
		t.Fatalf("error = %v, want %v", err, apperror.ErrInvalidPermissionScope)
	}
	recorder.assert(t, "permission.load")
}

func TestExecuteRejectsInvalidPermissionEffectAsTypedError(t *testing.T) {
	useCase, recorder, _, cmd := newFixture(true, permissions.ArticleManagePermissions)
	cmd.Effect = enums.PermissionEffect("invalid")

	err := useCase.Execute(context.Background(), cmd)
	if !errors.Is(err, domain.ErrInvalidPermissionEffect) {
		t.Fatalf("error = %v, want ErrInvalidPermissionEffect cause", err)
	}
	if appErr, ok := apperror.As(err); !ok || appErr.Kind != apperror.InvalidArgument {
		t.Fatalf("error = %v, want typed invalid argument", err)
	}
	recorder.assert(t, "permission.load")
}
