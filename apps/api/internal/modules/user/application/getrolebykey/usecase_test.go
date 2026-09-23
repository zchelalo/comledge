package getrolebykey

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type roleStore struct {
	role domain.Role
	key  domain.Key
}

func (store *roleStore) Create(context.Context, domain.Role) error { return nil }

func (store *roleStore) ByID(context.Context, domain.RoleID) (domain.Role, error) {
	return domain.Role{}, nil
}

func (store *roleStore) ByKey(_ context.Context, key domain.Key) (domain.Role, error) {
	store.key = key
	return store.role, nil
}

func (store *roleStore) ByIDForUpdate(context.Context, domain.RoleID) (domain.Role, error) {
	return domain.Role{}, nil
}

func (store *roleStore) List(context.Context, string, string, int32) ([]domain.Role, string, string, error) {
	return nil, "", "", nil
}

func (store *roleStore) Update(context.Context, domain.Role) error { return nil }

type roleRules struct{}

func (roleRules) GlobalRules(context.Context, domain.UserID) (authorize.Grants, error) {
	return authorize.Grants{
		Direct: []authorize.Rule{
			{Key: permissions.RoleManage, Effect: enums.PermissionEffectAllow},
		},
	}, nil
}

func TestExecuteLoadsActiveRoleByKey(t *testing.T) {
	t.Parallel()

	id, _ := domain.NewRoleID(uuid.NewV7())
	key, _ := domain.NewRoleKey("editor")
	name, _ := domain.NewName("Editor")
	store := &roleStore{role: domain.NewRole(id, key, name, "", time.Now())}
	useCase := New(store, authorize.NewChecker(roleRules{}))

	result, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), RoleKey: "editor"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if store.key.String() != "editor" {
		t.Fatalf("loaded key=%q", store.key.String())
	}
	if result.ID() != id {
		t.Fatalf("role id=%q", result.ID().String())
	}
}
