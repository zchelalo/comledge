package removepermission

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

type authReader struct{ recorder *recorder }

func (reader authReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	reader.recorder.add("authorize.global")
	return ports.AuthorizationGrants{Direct: []ports.AuthorizationRule{
		{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow},
		{Key: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow},
	}}, nil
}

type permissionStore struct {
	ports.PermissionStore
	recorder *recorder
	id       domain.PermissionID
}

func (store permissionStore) ByID(context.Context, domain.PermissionID) (domain.Permission, error) {
	store.recorder.add("permission.load")
	key, _ := domain.NewKey(permissions.SystemAdmin)
	return domain.NewPermission(store.id, key, "", time.Time{}), nil
}

type grantStore struct {
	ports.GrantStore
	recorder *recorder
	changed  bool
}

func (store grantStore) RemovePermission(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	store.recorder.add("permission.remove")
	return store.changed, nil
}

type superStore struct {
	recorder *recorder
	active   bool
	count    int64
}

func (store superStore) LockPermission(context.Context, domain.PermissionID) error {
	store.recorder.add("superadmin.lock")
	return nil
}

func (store superStore) IsActiveDirectSuperadmin(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	store.recorder.add("superadmin.active")
	return store.active, nil
}

func (store superStore) IsDirectSuperadmin(context.Context, domain.UserID, domain.PermissionID) (bool, error) {
	return store.active, nil
}

func (store superStore) CountActiveDirectSuperadmins(context.Context, domain.PermissionID) (int64, error) {
	store.recorder.add("superadmin.count")
	return store.count, nil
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

func newFixture(changed bool, count int64) (*UseCase, *recorder, *auditStore, Command) {
	recorder := &recorder{}
	permissionID, _ := domain.NewPermissionID(uuid.MustParse("00000000-0000-7000-8000-000000000010"))
	audit := &auditStore{recorder: recorder}
	guard := superadmin.NewGuard(superStore{recorder: recorder, active: true, count: count}, permissionID)
	useCase := New(
		grantStore{recorder: recorder, changed: changed},
		permissionStore{recorder: recorder, id: permissionID},
		authorize.NewChecker(authReader{recorder}),
		guard,
		audit,
		transactionManager{recorder},
		fixedClock{},
	)
	return useCase, recorder, audit, Command{
		ActorID:      uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		UserID:       uuid.MustParse("00000000-0000-7000-8000-000000000002"),
		PermissionID: permissionID.UUID(),
	}
}

func TestExecuteSystemAdminChecksLastAdminBeforeRemoval(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(true, 2)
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
		"superadmin.active",
		"superadmin.count",
		"permission.remove",
		"audit.append",
		"tx.commit",
	)
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
}

func TestExecuteRejectsLastSuperadminBeforeMutation(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(true, 1)
	if err := useCase.Execute(context.Background(), cmd); err != ports.ErrLastSuperadmin {
		t.Fatalf("error = %v, want %v", err, ports.ErrLastSuperadmin)
	}
	recorder.assert(
		t,
		"authorize.global",
		"permission.load",
		"authorize.global",
		"tx.begin",
		"superadmin.lock",
		"authorize.global",
		"superadmin.active",
		"superadmin.count",
		"tx.rollback",
	)
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteSystemAdminNoOpDoesNotAudit(t *testing.T) {
	useCase, recorder, audit, cmd := newFixture(false, 2)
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
		"superadmin.active",
		"superadmin.count",
		"permission.remove",
		"tx.commit",
	)
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}
