package setrolepermissions

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type roleManageReader struct{}

func (roleManageReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{Key: permissions.RoleManage, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type systemAdminStore struct {
	ports.PermissionStore
	permission domain.Permission
}

func (store systemAdminStore) ByID(context.Context, domain.PermissionID) (domain.Permission, error) {
	return store.permission, nil
}

type noTransaction struct{ calls int }

func (manager *noTransaction) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.calls++
	return fn(ctx)
}

type testClock struct{ now time.Time }

func (clock testClock) Now() time.Time { return clock.now }

func TestExecuteRejectsSystemAdminForRole(t *testing.T) {
	actorID, roleID, permissionUUID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	permissionID, _ := domain.NewPermissionID(permissionUUID)
	key, _ := domain.NewKey(permissions.SystemAdmin)
	now := time.Now().UTC()
	transactions := &noTransaction{}
	useCase := New(
		nil,
		nil,
		systemAdminStore{permission: domain.NewPermission(permissionID, key, "", now)},
		authorize.NewChecker(roleManageReader{}),
		nil,
		transactions,
		testClock{now: now},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			ActorID: actorID,
			RoleID:  roleID,
			Grants:  []Grant{{PermissionID: permissionUUID, Effect: enums.PermissionEffectAllow}},
		},
	)
	if err != ports.ErrSystemAdminDirectOnly {
		t.Fatalf("error = %v, want %v", err, ports.ErrSystemAdminDirectOnly)
	}
	if transactions.calls != 0 {
		t.Fatalf("transactions = %d, want 0", transactions.calls)
	}
}
