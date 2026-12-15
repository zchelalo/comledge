package setrolelevelpermission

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

type recorder struct{ calls []string }

func (recorder *recorder) add(call string) { recorder.calls = append(recorder.calls, call) }
func (recorder *recorder) assert(t *testing.T, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

type permissionRefs struct{ recorder *recorder }

func (refs permissionRefs) KeyByID(context.Context, domain.PermissionID) (string, error) {
	refs.recorder.add("permission.load")
	return permissions.ArticleManagePermissions, nil
}

type authReader struct{ recorder *recorder }

func (reader authReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	reader.recorder.add("authorize.global")
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
	}, nil
}

func (authReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (authReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

type catalogStore struct {
	ports.CatalogStore
	recorder *recorder
}

func (store catalogStore) ArticleLevelByIDForUpdate(
	context.Context,
	domain.ArticleLevelID,
) (domain.ArticleLevel, error) {
	store.recorder.add("article_level.lock")
	return domain.ArticleLevel{}, nil
}

type roleReferences struct{ recorder *recorder }

func (refs roleReferences) Lock(context.Context, domain.RoleID) error {
	refs.recorder.add("role.lock")
	return nil
}

type scopedStore struct {
	ports.ScopedPermissionStore
	recorder *recorder
	changed  bool
}

func (store scopedStore) SetRoleLevelPermission(context.Context, domain.ScopedPermission) (bool, error) {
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

func newFixture(changed bool) (*UseCase, *recorder, *auditStore, Command) {
	recorder := &recorder{}
	audit := &auditStore{recorder: recorder}
	useCase := New(
		scopedStore{recorder: recorder, changed: changed},
		permissionRefs{recorder},
		roleReferences{recorder},
		catalogStore{recorder: recorder},
		authorize.NewChecker(authReader{recorder}),
		audit,
		transactionManager{recorder},
		fixedClock{},
	)
	return useCase, recorder, audit, Command{
		ActorID:      uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		RoleID:       uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		LevelID:      uuid.MustParse("00000000-0000-7000-8000-000000000003"),
		PermissionID: uuid.MustParse("00000000-0000-7000-8000-000000000004"),
		Effect:       enums.PermissionEffectAllow,
	}
}

func TestExecuteLocksScopeAndRoleBeforeMutation(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(true)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"permission.load",
		"authorize.global",
		"tx.begin",
		"article_level.lock",
		"role.lock",
		"permission.set",
		"audit.append",
		"tx.commit",
	)
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
}

func TestExecuteNoOpDoesNotAudit(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(false)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"permission.load",
		"authorize.global",
		"tx.begin",
		"article_level.lock",
		"role.lock",
		"permission.set",
		"tx.commit",
	)
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteRejectsInvalidEffectBeforeAuthorization(t *testing.T) {
	useCase, recorder, _, cmd := newFixture(true)
	cmd.Effect = ""
	if err := useCase.Execute(context.Background(), cmd); !errors.Is(err, domain.ErrInvalidPermissionEffect) {
		t.Fatalf("error = %v, want %v", err, domain.ErrInvalidPermissionEffect)
	}
	recorder.assert(t, "permission.load")
}
