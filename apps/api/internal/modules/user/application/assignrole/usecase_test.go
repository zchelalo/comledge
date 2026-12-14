package assignrole

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

var (
	actorUUID = uuid.MustParse("00000000-0000-7000-8000-000000000001")
	userUUID  = uuid.MustParse("00000000-0000-7000-8000-000000000002")
	roleUUID  = uuid.MustParse("00000000-0000-7000-8000-000000000003")
	fixedTime = time.Unix(1_700_000_000, 0).UTC()
)

type callRecorder struct{ calls []string }

func (recorder *callRecorder) add(call string) { recorder.calls = append(recorder.calls, call) }

func (recorder *callRecorder) assert(t *testing.T, want ...string) {
	t.Helper()
	if !reflect.DeepEqual(recorder.calls, want) {
		t.Fatalf("calls = %v, want %v", recorder.calls, want)
	}
}

type assignReader struct{ recorder *callRecorder }

func (reader assignReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationGrants, error) {
	reader.recorder.add("authorize")
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{{Key: permissions.UserManage, Effect: enums.PermissionEffectAllow}},
	}, nil
}

type assignGrants struct {
	ports.GrantStore
	recorder *callRecorder
	changed  bool
	err      error
}

func (grants *assignGrants) AssignRole(context.Context, domain.UserRole) (bool, error) {
	grants.recorder.add("role.assign")
	return grants.changed, grants.err
}

type assignUsers struct {
	ports.UserStore
	recorder *callRecorder
	err      error
}

func (users *assignUsers) ByIDForUpdateIncludingDeleted(context.Context, domain.UserID) (domain.User, error) {
	users.recorder.add("user.lock")
	return domain.User{}, users.err
}

type assignRoles struct {
	ports.RoleStore
	recorder *callRecorder
	err      error
}

func (roles *assignRoles) ByIDForUpdate(context.Context, domain.RoleID) (domain.Role, error) {
	roles.recorder.add("role.lock")
	return domain.Role{}, roles.err
}

type assignAudit struct {
	recorder *callRecorder
	event    ports.AuditEvent
	calls    int
	err      error
}

func (audit *assignAudit) Append(_ context.Context, event ports.AuditEvent) error {
	audit.recorder.add("audit.append")
	audit.calls++
	audit.event = event
	return audit.err
}

type assignTx struct{ recorder *callRecorder }

func (transactions assignTx) Within(ctx context.Context, fn func(context.Context) error) error {
	transactions.recorder.add("tx.begin")
	if err := fn(ctx); err != nil {
		transactions.recorder.add("tx.rollback")
		return err
	}
	transactions.recorder.add("tx.commit")
	return nil
}

type assignClock struct{}

func (assignClock) Now() time.Time { return fixedTime }

func newFixture(changed bool) (*UseCase, *callRecorder, *assignGrants, *assignUsers, *assignRoles, *assignAudit) {
	recorder := &callRecorder{}
	grants := &assignGrants{recorder: recorder, changed: changed}
	users := &assignUsers{recorder: recorder}
	roles := &assignRoles{recorder: recorder}
	audit := &assignAudit{recorder: recorder}
	return New(
		grants,
		users,
		roles,
		authorize.NewChecker(assignReader{recorder}),
		audit,
		assignTx{recorder},
		assignClock{},
	), recorder, grants, users, roles, audit
}

func validCommand() Command { return Command{ActorID: actorUUID, UserID: userUUID, RoleID: roleUUID} }

func TestExecuteNoOpDoesNotAppendAudit(t *testing.T) {
	useCase, recorder, _, _, _, audit := newFixture(false)
	if err := useCase.Execute(context.Background(), validCommand()); err != nil {
		t.Fatal(err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "role.lock", "role.assign", "tx.commit")
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteAppendsAuditAfterMutation(t *testing.T) {
	useCase, recorder, _, _, _, audit := newFixture(true)
	if err := useCase.Execute(context.Background(), validCommand()); err != nil {
		t.Fatal(err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "role.lock", "role.assign", "audit.append", "tx.commit")
	if audit.event.Action != "user.role_assigned" || audit.event.EntityType != "user" ||
		*audit.event.EntityID != userUUID {
		t.Fatalf("unexpected audit event: %+v", audit.event)
	}
	if audit.event.ActorID != actorUUID || !audit.event.CreatedAt.Equal(fixedTime) {
		t.Fatalf("unexpected audit actor/time: actor=%v created_at=%v", audit.event.ActorID, audit.event.CreatedAt)
	}
	var metadata struct {
		RoleID uuid.UUID `json:"role_id"`
	}
	if err := json.Unmarshal(audit.event.Metadata, &metadata); err != nil {
		t.Fatal(err)
	}
	if metadata.RoleID != roleUUID {
		t.Fatalf("role_id = %v, want %v", metadata.RoleID, roleUUID)
	}
}

func TestExecuteRollsBackWhenAuditFails(t *testing.T) {
	useCase, recorder, _, _, _, audit := newFixture(true)
	audit.err = errors.New("audit failed")

	if err := useCase.Execute(context.Background(), validCommand()); err == nil || err.Error() != "audit failed" {
		t.Fatalf("error = %v", err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "role.lock", "role.assign", "audit.append", "tx.rollback")
}

func TestExecuteRollsBackWhenUserLockFails(t *testing.T) {
	useCase, recorder, _, users, _, audit := newFixture(true)
	users.err = errors.New("user lock failed")

	if err := useCase.Execute(context.Background(), validCommand()); err == nil || err.Error() != "user lock failed" {
		t.Fatalf("error = %v", err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "tx.rollback")
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteRollsBackWhenRoleLockFails(t *testing.T) {
	useCase, recorder, _, _, roles, audit := newFixture(true)
	roles.err = errors.New("role lock failed")

	if err := useCase.Execute(context.Background(), validCommand()); err == nil || err.Error() != "role lock failed" {
		t.Fatalf("error = %v", err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "role.lock", "tx.rollback")
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteRollsBackWhenAssignmentFails(t *testing.T) {
	useCase, recorder, grants, _, _, audit := newFixture(true)
	grants.err = errors.New("assignment failed")
	if err := useCase.Execute(context.Background(), validCommand()); err == nil || err.Error() != "assignment failed" {
		t.Fatalf("error = %v", err)
	}
	recorder.assert(t, "authorize", "tx.begin", "user.lock", "role.lock", "role.assign", "tx.rollback")
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

var _ tx.Manager = assignTx{}
