package setpermissions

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

type allowReader struct{}

func (allowReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type permissionStore struct {
	ports.PermissionStore
	items map[domain.PermissionID]domain.Permission
}

func (store permissionStore) ByID(_ context.Context, id domain.PermissionID) (domain.Permission, error) {
	return store.items[id], nil
}

type userStore struct{ ports.UserStore }

func (userStore) ByIDForUpdateIncludingDeleted(_ context.Context, id domain.UserID) (domain.User, error) {
	email, _ := domain.NewEmail("target@example.com")
	return domain.NewUser(id, email, time.Now()), nil
}

type grantStore struct {
	ports.GrantStore
	writes int
	change bool
}

func (store *grantStore) SetPermission(context.Context, domain.UserPermission) (bool, error) {
	store.writes++
	return store.change, nil
}

type auditAppender struct {
	events int
}

func (appender *auditAppender) Append(context.Context, ports.AuditEvent) error {
	appender.events++
	return nil
}

type transactionManager struct{ calls int }

func (manager *transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	manager.calls++
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func TestExecuteSetsBatchInOneTransaction(t *testing.T) {
	actorID, userID, firstID, secondID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	firstPermissionID, _ := domain.NewPermissionID(firstID)
	secondPermissionID, _ := domain.NewPermissionID(secondID)
	firstKey, _ := domain.NewKey(permissions.ArticleView)
	secondKey, _ := domain.NewKey(permissions.ArticleEdit)
	now := time.Now().UTC()
	grants := &grantStore{change: true}
	audit := &auditAppender{}
	transactions := &transactionManager{}
	useCase := New(
		grants,
		userStore{},
		permissionStore{items: map[domain.PermissionID]domain.Permission{
			firstPermissionID:  domain.NewPermission(firstPermissionID, firstKey, "", now),
			secondPermissionID: domain.NewPermission(secondPermissionID, secondKey, "", now),
		}},
		authorize.NewChecker(allowReader{}),
		nil,
		audit,
		transactions,
		fixedClock{now: now},
	)

	err := useCase.Execute(context.Background(), Command{ActorID: actorID, UserID: userID, Grants: []Grant{
		{PermissionID: firstID, Effect: enums.PermissionEffectAllow},
		{PermissionID: secondID, Effect: enums.PermissionEffectDeny},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if transactions.calls != 1 || grants.writes != 2 || audit.events != 2 {
		t.Fatalf("transactions=%d writes=%d audits=%d", transactions.calls, grants.writes, audit.events)
	}
}

func TestExecuteRejectsDuplicateBeforeTransaction(t *testing.T) {
	actorID, userID, permissionUUID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	permissionID, _ := domain.NewPermissionID(permissionUUID)
	key, _ := domain.NewKey(permissions.ArticleView)
	transactions := &transactionManager{}
	useCase := New(
		&grantStore{},
		userStore{},
		permissionStore{
			items: map[domain.PermissionID]domain.Permission{
				permissionID: domain.NewPermission(permissionID, key, "", time.Now()),
			},
		},
		authorize.NewChecker(allowReader{}),
		nil,
		&auditAppender{},
		transactions,
		fixedClock{now: time.Now()},
	)
	err := useCase.Execute(context.Background(), Command{ActorID: actorID, UserID: userID, Grants: []Grant{
		{PermissionID: permissionUUID, Effect: enums.PermissionEffectAllow},
		{PermissionID: permissionUUID, Effect: enums.PermissionEffectDeny},
	}})
	if err != ErrInvalidBatch {
		t.Fatalf("error = %v, want %v", err, ErrInvalidBatch)
	}
	if transactions.calls != 0 {
		t.Fatalf("transactions = %d, want 0", transactions.calls)
	}
}
