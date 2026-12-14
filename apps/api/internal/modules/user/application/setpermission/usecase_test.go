package setpermission

import (
	"context"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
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

type permissionReader struct{ recorder *recorder }

func (reader permissionReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	reader.recorder.add("authorize.global")
	return ports.AuthorizationGrants{Direct: []ports.AuthorizationRule{
		{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow},
		{Key: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow},
	}}, nil
}

type permissionStore struct {
	ports.PermissionStore
	recorder     *recorder
	permissionID domain.PermissionID
}

func (store permissionStore) ByID(context.Context, domain.PermissionID) (domain.Permission, error) {
	store.recorder.add("permission.load")
	key, _ := domain.NewKey(permissions.SystemAdmin)
	return domain.NewPermission(store.permissionID, key, "", fixedTime), nil
}

type grantStore struct {
	ports.GrantStore
	recorder *recorder
	changed  bool
}

func (store grantStore) SetPermission(context.Context, domain.UserPermission) (bool, error) {
	store.recorder.add("permission.set")
	return store.changed, nil
}

type userStore struct {
	ports.UserStore
	recorder *recorder
}

func (store userStore) ByIDForUpdateIncludingDeleted(context.Context, domain.UserID) (domain.User, error) {
	store.recorder.add("user.lock")
	return domain.User{}, nil
}

type superadminStore struct {
	ports.SuperadminStore
	recorder *recorder
}

func (store superadminStore) LockPermission(context.Context, domain.PermissionID) error {
	store.recorder.add("superadmin.lock")
	return nil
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

func (fixedClock) Now() time.Time { return fixedTime }

var fixedTime = time.Unix(1_700_000_000, 0).UTC()

func newFixture(changed bool) (*UseCase, *recorder, *auditStore, Command) {
	recorder := &recorder{}
	permissionID, _ := domain.NewPermissionID(uuid.MustParse("00000000-0000-7000-8000-000000000010"))
	audit := &auditStore{recorder: recorder}
	guard := superadmin.NewGuard(superadminStore{recorder: recorder}, permissionID)
	useCase := New(
		grantStore{recorder: recorder, changed: changed},
		userStore{recorder: recorder},
		permissionStore{recorder: recorder, permissionID: permissionID},
		authorize.NewChecker(permissionReader{recorder: recorder}),
		guard,
		audit,
		transactionManager{recorder: recorder},
		fixedClock{},
	)
	return useCase, recorder, audit, Command{
		ActorID:      uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		UserID:       uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		PermissionID: permissionID.UUID(),
		Effect:       enums.PermissionEffectAllow,
	}
}

func TestExecuteSystemAdminLocksAndRechecksBeforeMutation(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(true)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"authorize.global",
		"permission.load",
		"authorize.global",
		"tx.begin",
		"superadmin.lock",
		"authorize.global",
		"user.lock",
		"permission.set",
		"audit.append",
		"tx.commit",
	)
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
}

func TestExecuteSystemAdminNoOpDoesNotAudit(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(false)
	if err := useCase.Execute(context.Background(), cmd); err != nil {
		t.Fatal(err)
	}
	recorder.assert(
		t,
		"authorize.global",
		"permission.load",
		"authorize.global",
		"tx.begin",
		"superadmin.lock",
		"authorize.global",
		"user.lock",
		"permission.set",
		"tx.commit",
	)
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteRejectsSystemAdminDenyBeforeTransaction(t *testing.T) {
	useCase, recorder, _, cmd := newFixture(true)
	cmd.Effect = enums.PermissionEffectDeny
	if err := useCase.Execute(context.Background(), cmd); err != ports.ErrSystemAdminAllowOnly {
		t.Fatalf("error = %v, want %v", err, ports.ErrSystemAdminAllowOnly)
	}
	recorder.assert(t, "authorize.global", "permission.load")
}
