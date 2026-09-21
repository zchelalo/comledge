package restore

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type restoreUserStore struct {
	ports.UserStore
	target   domain.User
	active   domain.User
	emailErr error
	updates  int
}

func (store *restoreUserStore) ByIDForUpdateIncludingDeleted(
	context.Context,
	domain.UserID,
) (domain.User, error) {
	return store.target, nil
}

func (store *restoreUserStore) ByEmail(
	context.Context,
	domain.Email,
) (domain.User, error) {
	return store.active, store.emailErr
}

func (store *restoreUserStore) Update(context.Context, domain.User) error {
	store.updates++
	return nil
}

type restoreAuthorizationReader struct{}

func (restoreAuthorizationReader) GlobalRules(
	context.Context,
	domain.UserID,
) (authorize.Grants, error) {
	return authorize.Grants{
		Direct: []authorize.Rule{
			{Key: "user.manage", Effect: enums.PermissionEffectAllow},
		},
		Roles: map[domain.RoleID][]authorize.Rule{},
	}, nil
}

type restoreSuperadminStore struct {
	ports.SuperadminStore
	direct bool
}

func (restoreSuperadminStore) LockPermission(context.Context, domain.PermissionID) error {
	return nil
}

func (store restoreSuperadminStore) IsDirectSuperadmin(
	context.Context,
	domain.UserID,
	domain.PermissionID,
) (bool, error) {
	return store.direct, nil
}

type restoreTransactions struct{}

func (restoreTransactions) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

type restoreClock struct{ now time.Time }

func (clock restoreClock) Now() time.Time { return clock.now }

func TestExecuteRejectsEmailOwnedByActiveUser(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	email, _ := domain.NewEmail("shared@example.com")
	targetID, _ := domain.NewUserID(uuid.NewV7())
	target := domain.NewUser(targetID, email, now)
	target.SoftDelete(now)
	activeID, _ := domain.NewUserID(uuid.NewV7())
	active := domain.NewUser(activeID, email, now)
	store := &restoreUserStore{target: target, active: active}
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	useCase := New(
		store,
		authorize.NewChecker(restoreAuthorizationReader{}),
		superadmin.NewGuard(restoreSuperadminStore{}, permissionID),
		nil,
		restoreTransactions{},
		restoreClock{now: now},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), UserID: targetID.UUID()},
	)
	if err != ports.ErrEmailTaken {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrEmailTaken)
	}
	if store.updates != 0 {
		t.Fatalf("Update() calls = %d, want 0", store.updates)
	}
}

func TestExecuteIsNoOpForActiveUser(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	email, _ := domain.NewEmail("active@example.com")
	targetID, _ := domain.NewUserID(uuid.NewV7())
	target := domain.NewUser(targetID, email, now)
	store := &restoreUserStore{target: target}
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	useCase := New(
		store,
		authorize.NewChecker(restoreAuthorizationReader{}),
		superadmin.NewGuard(restoreSuperadminStore{}, permissionID),
		nil,
		restoreTransactions{},
		restoreClock{now: now},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), UserID: targetID.UUID()},
	)
	if err != nil {
		t.Fatal(err)
	}
	if store.updates != 0 {
		t.Fatalf("Update() calls = %d, want 0", store.updates)
	}
}

func TestExecuteRequiresSystemAdminToRestoreDirectSuperadmin(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	email, _ := domain.NewEmail("superadmin@example.com")
	targetID, _ := domain.NewUserID(uuid.NewV7())
	target := domain.NewUser(targetID, email, now)
	target.SoftDelete(now)
	store := &restoreUserStore{target: target, emailErr: ports.ErrUserNotFound}
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())
	useCase := New(
		store,
		authorize.NewChecker(restoreAuthorizationReader{}),
		superadmin.NewGuard(restoreSuperadminStore{direct: true}, permissionID),
		nil,
		restoreTransactions{},
		restoreClock{now: now},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), UserID: targetID.UUID()},
	)
	if err != ports.ErrSystemAdminRequiresSuperadmin {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrSystemAdminRequiresSuperadmin)
	}
}
