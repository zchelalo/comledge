package update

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

type userStore struct {
	ports.UserStore
	user       domain.User
	emailOwner *domain.User
	locked     *domain.User
	updated    bool
}

func (store *userStore) ByID(context.Context, domain.UserID) (domain.User, error) {
	return store.user, nil
}

func (store *userStore) ByIDForUpdate(context.Context, domain.UserID) (domain.User, error) {
	if store.locked != nil {
		return *store.locked, nil
	}
	if store.user.IsDeleted() {
		return domain.User{}, ports.ErrUserNotFound
	}
	return store.user, nil
}

func (store *userStore) ByIDForUpdateIncludingDeleted(context.Context, domain.UserID) (domain.User, error) {
	return store.user, nil
}

func (store *userStore) ByEmailIncludingDeleted(context.Context, domain.Email) (domain.User, error) {
	if store.emailOwner == nil {
		return domain.User{}, ports.ErrUserNotFound
	}
	return *store.emailOwner, nil
}

func (store *userStore) Update(_ context.Context, user domain.User) error {
	store.user = user
	store.updated = true
	return nil
}

type authorizationReader struct{ manage bool }

func (reader authorizationReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	rules := []ports.AuthorizationRule{}
	if reader.manage {
		rules = append(rules, ports.AuthorizationRule{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow})
	}
	return ports.AuthorizationGrants{Direct: rules, Roles: map[domain.RoleID][]ports.AuthorizationRule{}}, nil
}

type auditAppender struct{ events []ports.AuditEvent }

func (appender *auditAppender) Append(_ context.Context, event ports.AuditEvent) error {
	appender.events = append(appender.events, event)
	return nil
}

type transactionManager struct{}

func (transactionManager) Within(ctx context.Context, operation func(context.Context) error) error {
	return operation(ctx)
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func TestExecuteAllowsSelfProfileUpdateWithoutManagePermission(t *testing.T) {
	user := userFixture(t)
	store := &userStore{user: user}
	audit := &auditAppender{}
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{}),
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID:       user.ID().UUID(),
		UserID:        user.ID().UUID(),
		FirstName:     "María",
		FirstLastName: "García",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !store.updated || store.user.DisplayName() != "María García" || store.user.Email() != user.Email() || len(audit.events) != 1 {
		t.Fatalf("user=%#v updated=%v audit=%d", store.user, store.updated, len(audit.events))
	}
}

func TestExecutePreventsSelfEmailChangeWithoutManagePermission(t *testing.T) {
	user := userFixture(t)
	email := "other@example.com"
	useCase := New(
		&userStore{user: user},
		authorize.NewChecker(authorizationReader{}),
		&auditAppender{},
		transactionManager{},
		fixedClock{},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID:       user.ID().UUID(),
		UserID:        user.ID().UUID(),
		Email:         &email,
		FirstName:     "María",
		FirstLastName: "García",
	})
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("error=%v", err)
	}
}

func TestExecuteRequiresNamesAndEmailForManagedUser(t *testing.T) {
	user := userFixture(t)
	actorID := uuid.NewV7()
	useCase := New(
		&userStore{user: user},
		authorize.NewChecker(authorizationReader{manage: true}),
		&auditAppender{},
		transactionManager{},
		fixedClock{},
	)

	if err := useCase.Execute(context.Background(), Command{
		ActorID: actorID,
		UserID:  user.ID().UUID(),
	}); !errors.Is(err, ErrInvalidProfileName) {
		t.Fatalf("missing names error=%v", err)
	}
	if err := useCase.Execute(context.Background(), Command{
		ActorID:       actorID,
		UserID:        user.ID().UUID(),
		FirstName:     "María",
		FirstLastName: "García",
	}); !errors.Is(err, ErrEmailRequired) {
		t.Fatalf("missing email error=%v", err)
	}
}

func TestExecuteRejectsEmailOwnedByDeactivatedUser(t *testing.T) {
	user := userFixture(t)
	ownerID, _ := domain.NewUserID(uuid.NewV7())
	email, _ := domain.NewEmail("inactive@example.com")
	owner := domain.NewUser(ownerID, email, time.Now())
	owner.SoftDelete(time.Now())
	store := &userStore{user: user, emailOwner: &owner}
	newEmail := email.String()
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{manage: true}),
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:       uuid.NewV7(),
			UserID:        user.ID().UUID(),
			Email:         &newEmail,
			FirstName:     "María",
			FirstLastName: "García",
		},
	)
	if err != ports.ErrEmailBelongsToDeactivatedUser {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrEmailBelongsToDeactivatedUser)
	}
	if store.updated {
		t.Fatal("Update() was called")
	}
}

func TestExecuteRejectsDeactivatedSelfUpdate(t *testing.T) {
	user := userFixture(t)
	user.SoftDelete(time.Now())
	store := &userStore{user: user}
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{}),
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID:       user.ID().UUID(),
		UserID:        user.ID().UUID(),
		FirstName:     "María",
		FirstLastName: "García",
	})
	if !errors.Is(err, ports.ErrUserNotFound) {
		t.Fatalf("error = %v, want %v", err, ports.ErrUserNotFound)
	}
	if store.updated {
		t.Fatal("Update() was called for a deactivated self update")
	}
}

func TestExecuteGatesSelfEmailChangeOnLockedRow(t *testing.T) {
	user := userFixture(t)
	locked := user
	changedEmail, _ := domain.NewEmail("renamed@example.com")
	locked.ChangeEmail(changedEmail, time.Now())
	store := &userStore{user: user, locked: &locked}
	requested := user.Email().String()
	useCase := New(
		store,
		authorize.NewChecker(authorizationReader{}),
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID:       user.ID().UUID(),
		UserID:        user.ID().UUID(),
		Email:         &requested,
		FirstName:     "María",
		FirstLastName: "García",
	})
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("error = %v, want %v", err, authorize.ErrForbidden)
	}
	if store.updated {
		t.Fatal("Update() was called without user.manage for a concurrent email change")
	}
}

func userFixture(t *testing.T) domain.User {
	t.Helper()
	id, _ := domain.NewUserID(uuid.NewV7())
	email, _ := domain.NewEmail("user@example.com")
	name, _ := domain.NewPersonName("", "", "", "")
	now := time.Now()
	return domain.RehydrateUserProfile(id, email, name, now, now, nil)
}
