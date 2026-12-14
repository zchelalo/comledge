package getrole

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type roleStore struct {
	ports.RoleStore
	byID     domain.Role
	byIDErr  error
	byKey    domain.Role
	byKeyErr error
	idCalls  int
	keyCalls int
	lastKey  string
}

func (store *roleStore) ByID(context.Context, domain.RoleID) (domain.Role, error) {
	store.idCalls++
	return store.byID, store.byIDErr
}

func (store *roleStore) ByKey(_ context.Context, key domain.Key) (domain.Role, error) {
	store.keyCalls++
	store.lastKey = key.String()
	return store.byKey, store.byKeyErr
}

type allowedRules struct{ ports.AuthorizationReader }

func (allowedRules) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{
			Key:    permissions.RoleManage,
			Effect: enums.PermissionEffectAllow,
		}},
	}, nil
}

func newTestCase(store *roleStore) *UseCase {
	return New(store, authorize.NewChecker(allowedRules{}))
}

func newRoleFixture(t *testing.T) (domain.Role, string) {
	t.Helper()
	roleID, _ := domain.NewRoleID(uuid.NewV7())
	key, _ := domain.NewRoleKey("editor")
	name, _ := domain.NewName("Editor")
	return domain.NewRole(roleID, key, name, "", time.Now()), roleID.String()
}

func TestExecuteResolvesIdentifierByShape(t *testing.T) {
	stored, storedID := newRoleFixture(t)

	t.Run("uuid loads by id", func(t *testing.T) {
		store := &roleStore{byID: stored}
		result, err := newTestCase(store).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: storedID},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || store.idCalls != 1 || store.keyCalls != 0 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), store.idCalls, store.keyCalls)
		}
	})

	t.Run("key loads by key", func(t *testing.T) {
		store := &roleStore{byKey: stored}
		result, err := newTestCase(store).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: "editor"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || store.idCalls != 0 || store.keyCalls != 1 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), store.idCalls, store.keyCalls)
		}
	})

	t.Run("missing uuid falls back to the key", func(t *testing.T) {
		missing := uuid.NewV7().String()
		store := &roleStore{
			byIDErr: ports.ErrRoleNotFound,
			byKey:   stored,
		}
		result, err := newTestCase(store).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: missing},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || store.keyCalls != 1 || store.lastKey != missing {
			t.Fatalf("id=%q byKey=%d key=%q", result.ID().String(), store.keyCalls, store.lastKey)
		}
	})

	t.Run("other failures do not fall back", func(t *testing.T) {
		cause := errors.New("connection reset")
		store := &roleStore{byIDErr: cause}
		_, err := newTestCase(store).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: storedID},
		)
		if !errors.Is(err, cause) {
			t.Fatalf("err = %v, want the load failure", err)
		}
		if store.keyCalls != 0 {
			t.Fatal("a load failure must not trigger a second lookup")
		}
	})
}

func TestExecuteRejectsNilIdentifier(t *testing.T) {
	store := &roleStore{}
	_, err := newTestCase(store).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Identifier: "00000000-0000-0000-0000-000000000000"},
	)
	if !errors.Is(err, ports.ErrRoleNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if store.idCalls != 0 || store.keyCalls != 0 {
		t.Fatal("a nil uuid must not reach the store")
	}
}
