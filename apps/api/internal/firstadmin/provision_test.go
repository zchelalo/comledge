package firstadmin

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	userdomain "github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type permissionReader struct {
	permission userdomain.Permission
	err        error
}

func (reader permissionReader) ByKey(context.Context, userdomain.Key) (userdomain.Permission, error) {
	return reader.permission, reader.err
}

type userStore struct {
	active  int64
	deleted int64
	created []userdomain.User
	err     error
}

func (store *userStore) CountAll(context.Context) (int64, error) {
	return store.active + store.deleted, nil
}

func (store *userStore) Create(_ context.Context, user userdomain.User, _ string) error {
	if store.err != nil {
		return store.err
	}
	store.created = append(store.created, user)
	return nil
}

type superadminStore struct {
	locked     bool
	active     int64
	lockErr    error
	countErr   error
	lockCalls  int
	afterLock  bool
	lockDuring bool
}

func (store *superadminStore) LockPermission(context.Context, userdomain.PermissionID) error {
	store.lockCalls++
	if store.lockErr != nil {
		return store.lockErr
	}
	store.locked = true
	store.lockDuring = true
	return nil
}

func (store *superadminStore) CountActiveDirectSuperadmins(
	context.Context,
	userdomain.PermissionID,
) (int64, error) {
	store.afterLock = store.locked
	store.lockDuring = false
	return store.active, store.countErr
}

type grantStore struct {
	grants []userdomain.UserPermission
	err    error
}

func (store *grantStore) SetPermission(
	_ context.Context,
	grant userdomain.UserPermission,
) (bool, error) {
	if store.err != nil {
		return false, store.err
	}
	store.grants = append(store.grants, grant)
	return true, nil
}

type auditAppender struct {
	events []AuditEvent
	failOn string
}

func (appender *auditAppender) Append(_ context.Context, event AuditEvent) error {
	if event.Action == appender.failOn {
		return errors.New("audit unavailable")
	}
	appender.events = append(appender.events, event)
	return nil
}

type transactionManager struct{ calls int }

func (manager *transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.calls++
	return fn(ctx)
}

type hasher struct{ err error }

func (hasher hasher) Hash(context.Context, string) (string, error) {
	if hasher.err != nil {
		return "", hasher.err
	}
	return "hashed-password", nil
}

func (hasher) Compare(context.Context, string, string) error { return nil }

type sequenceIDs struct{ next int }

func (ids *sequenceIDs) NewUUID() uuid.UUID {
	ids.next++
	raw := uuid.NewV7()
	raw[len(raw)-1] = byte(ids.next)
	return raw
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func systemAdminPermission(t *testing.T) userdomain.Permission {
	t.Helper()
	key, err := userdomain.NewKey("system.admin")
	if err != nil {
		t.Fatal(err)
	}
	id, err := userdomain.NewPermissionID(uuid.NewV7())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return userdomain.NewPermission(id, key, "system administrator", now)
}

func validInput() *Input {
	return &Input{
		Email:     "admin@example.com",
		FirstName: "Ada",
		LastName:  "Lovelace",
		Password:  "a-sufficiently-long-password",
	}
}

func newProvisioner(
	t *testing.T,
	users *userStore,
	superadmins *superadminStore,
	grants *grantStore,
	audit *auditAppender,
	transactions *transactionManager,
	now time.Time,
) *Provisioner {
	t.Helper()
	return New(
		permissionReader{permission: systemAdminPermission(t)},
		users,
		superadmins,
		grants,
		audit,
		transactions,
		hasher{},
		&sequenceIDs{},
		fixedClock{now: now},
	)
}

func TestProvisionCreatesUserGrantAndAuditInOneTransaction(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	users := &userStore{}
	superadmins := &superadminStore{}
	grants := &grantStore{}
	audit := &auditAppender{}
	transactions := &transactionManager{}
	provisioner := newProvisioner(t, users, superadmins, grants, audit, transactions, now)

	result, err := provisioner.Provision(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	if !result.Created || result.UserID == uuid.Nil() {
		t.Fatalf("result=%+v", result)
	}
	if transactions.calls != 1 {
		t.Fatalf("transactions=%d", transactions.calls)
	}
	if !superadmins.afterLock || superadmins.lockCalls != 1 {
		t.Fatalf("the permission row must be locked before counting: %+v", superadmins)
	}
	if len(users.created) != 1 {
		t.Fatalf("users=%d", len(users.created))
	}
	if users.created[0].ID().UUID() != result.UserID {
		t.Fatal("the created user must match the reported id")
	}
	if !users.created[0].CreatedAt().Equal(now) || !users.created[0].UpdatedAt().Equal(now) {
		t.Fatal("the mutation must use the application timestamp")
	}
	if len(grants.grants) != 1 {
		t.Fatalf("grants=%d", len(grants.grants))
	}
	grant := grants.grants[0]
	if grant.Effect() != enums.PermissionEffectAllow || grant.GrantedBy() != grant.UserID() {
		t.Fatalf("grant=%+v", grant)
	}
	if len(audit.events) != 2 {
		t.Fatalf("events=%d", len(audit.events))
	}
	for _, event := range audit.events {
		if event.EntityID == nil || *event.EntityID != result.UserID {
			t.Fatalf("event entity=%v", event.EntityID)
		}
		if !event.CreatedAt.Equal(now) {
			t.Fatalf("event timestamp=%v", event.CreatedAt)
		}
	}
	if audit.events[0].Action != "user.created" || audit.events[1].Action != "user.permission_set" {
		t.Fatalf("actions=%s,%s", audit.events[0].Action, audit.events[1].Action)
	}
}

func TestProvisionIsNoOpWhenAnActiveSuperadminExists(t *testing.T) {
	users := &userStore{active: 3}
	superadmins := &superadminStore{active: 1}
	grants := &grantStore{}
	audit := &auditAppender{}
	transactions := &transactionManager{}
	provisioner := newProvisioner(
		t, users, superadmins, grants, audit, transactions, time.Now().UTC(),
	)

	result, err := provisioner.Provision(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Created || len(users.created) != 0 || len(grants.grants) != 0 || len(audit.events) != 0 {
		t.Fatalf("a no-op must not write: %+v", result)
	}
}

func TestProvisionRequiresRecoveryWhenUsersHaveNoActiveSuperadmin(t *testing.T) {
	users := &userStore{active: 2}
	superadmins := &superadminStore{}
	provisioner := newProvisioner(
		t,
		users,
		superadmins,
		&grantStore{},
		&auditAppender{},
		&transactionManager{},
		time.Now().UTC(),
	)

	_, err := provisioner.Provision(context.Background(), validInput())
	if !errors.Is(err, ErrDatabaseWithoutSuperadmin) {
		t.Fatalf("err=%v", err)
	}
	if len(users.created) != 0 {
		t.Fatal("a recovery error must not create a user")
	}
}

func TestProvisionDoesNotCreateWithoutInputOrWithInvalidInput(t *testing.T) {
	now := time.Now().UTC()
	users := &userStore{}
	provisioner := newProvisioner(
		t, users, &superadminStore{}, &grantStore{}, &auditAppender{}, &transactionManager{}, now,
	)

	if _, err := provisioner.Provision(context.Background(), nil); !errors.Is(
		err,
		ErrDatabaseEmptyWithoutInput,
	) {
		t.Fatalf("err=%v", err)
	}

	invalid := validInput()
	invalid.Password = "short"
	if _, err := provisioner.Provision(context.Background(), invalid); !errors.Is(err, ErrInputInvalid) {
		t.Fatalf("err=%v", err)
	}
	if len(users.created) != 0 {
		t.Fatal("invalid input must not create a user")
	}
}

func TestProvisionReportsAuditFailure(t *testing.T) {
	users := &userStore{}
	audit := &auditAppender{failOn: "user.permission_set"}
	provisioner := newProvisioner(
		t,
		users,
		&superadminStore{},
		&grantStore{},
		audit,
		&transactionManager{},
		time.Now().UTC(),
	)

	result, err := provisioner.Provision(context.Background(), validInput())
	if err == nil {
		t.Fatal("expected the audit failure to be reported")
	}
	if result.Created {
		t.Fatal("a failed audit must not report a creation")
	}
}
