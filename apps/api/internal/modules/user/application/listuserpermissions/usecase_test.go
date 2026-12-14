package listuserpermissions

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

type allowUserManage struct{}

func (allowUserManage) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type existingUserStore struct{ ports.UserStore }

func (existingUserStore) ByIDIncludingDeleted(_ context.Context, id domain.UserID) (domain.User, error) {
	email, _ := domain.NewEmail("target@example.com")
	return domain.NewUser(id, email, time.Now()), nil
}

type grantReader struct {
	ports.UserGrantReader
	items []ports.PermissionGrantView
}

func (reader grantReader) UserPermissions(context.Context, domain.UserID) ([]ports.PermissionGrantView, error) {
	return reader.items, nil
}

func TestExecuteReturnsUserPermissionGrants(t *testing.T) {
	permissionID := uuid.NewV7()
	want := []ports.PermissionGrantView{
		{PermissionID: permissionID, PermissionKey: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow},
	}
	useCase := New(existingUserStore{}, grantReader{items: want}, authorize.NewChecker(allowUserManage{}))

	result, err := useCase.Execute(context.Background(), Command{ActorID: uuid.NewV7(), UserID: uuid.NewV7()})
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 || result[0].PermissionID != permissionID ||
		result[0].PermissionKey != permissions.SystemAdmin {
		t.Fatalf("result = %#v, want %#v", result, want)
	}
}
