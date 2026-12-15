package listbyentity

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type auditStore struct {
	err   error
	calls int
}

func (store *auditStore) Append(context.Context, domain.AuditEvent) error {
	return nil
}

func (store *auditStore) ListByEntity(
	context.Context,
	string,
	uuid.UUID,
	string,
	int32,
) ([]domain.AuditEvent, string, string, error) {
	store.calls++
	if store.err != nil {
		return nil, "", "", store.err
	}
	return nil, "", "", nil
}

type authorizerStub struct {
	err error
}

func (stub authorizerStub) CheckAuditAccess(context.Context, AccessRequest) error {
	return stub.err
}

func contextWithLogs(t *testing.T) (context.Context, *observer.ObservedLogs) {
	t.Helper()
	core, observed := observer.New(zapcore.DebugLevel)
	var ctx context.Context
	capture := middleware.New(zap.New(core), "").InjectLogger(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			ctx = r.Context()
		}),
	)
	capture.ServeHTTP(
		httptest.NewRecorder(),
		httptest.NewRequest(http.MethodGet, "/", nil),
	)
	if ctx == nil {
		t.Fatal("logger context was not captured")
	}
	return ctx, observed
}

func command() Command {
	return Command{
		ActorID:    uuid.NewV7(),
		EntityType: "article",
		EntityID:   uuid.NewV7(),
		Limit:      10,
	}
}

func TestExecuteExpectedAccessDenialLogsWarnWithStage(t *testing.T) {
	denied := apperror.New(apperror.Forbidden, "forbidden", "denied")
	useCase := New(&auditStore{}, authorizerStub{err: denied})
	ctx, observed := contextWithLogs(t)

	_, err := useCase.Execute(ctx, command())
	if !errors.Is(err, denied) {
		t.Fatalf("error = %v, want %v", err, denied)
	}

	entries := observed.FilterMessage("failed to authorize audit access").All()
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	if entries[0].Level != zapcore.WarnLevel {
		t.Fatalf("level = %v, want warn", entries[0].Level)
	}
	if entries[0].ContextMap()["stage"] != "authorize" {
		t.Fatalf("fields = %v", entries[0].ContextMap())
	}
}

func TestExecuteUnexpectedStoreFailureLogsErrorWithStage(t *testing.T) {
	cause := errors.New("audit store unavailable")
	store := &auditStore{err: cause}
	useCase := New(store, authorizerStub{})
	ctx, observed := contextWithLogs(t)

	_, err := useCase.Execute(ctx, command())
	if !errors.Is(err, cause) {
		t.Fatalf("error = %v, want %v", err, cause)
	}
	if store.calls != 1 {
		t.Fatalf("store calls = %d, want 1", store.calls)
	}

	entries := observed.FilterMessage("failed to list audit events").All()
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	if entries[0].Level != zapcore.ErrorLevel {
		t.Fatalf("level = %v, want error", entries[0].Level)
	}
	fields := entries[0].ContextMap()
	if fields["stage"] != "list_audit" || fields["entity_type"] != "article" {
		t.Fatalf("fields = %v", fields)
	}
}

func TestExecuteUnexpectedAuthorizationFailureLogsErrorWithStage(t *testing.T) {
	cause := errors.New("authorization query failed")
	useCase := New(&auditStore{}, authorizerStub{err: cause})
	ctx, observed := contextWithLogs(t)

	_, err := useCase.Execute(ctx, command())
	if !errors.Is(err, cause) {
		t.Fatalf("error = %v, want %v", err, cause)
	}

	entries := observed.FilterMessage("failed to authorize audit access").All()
	if len(entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(entries))
	}
	if entries[0].Level != zapcore.ErrorLevel {
		t.Fatalf("level = %v, want error", entries[0].Level)
	}
	if entries[0].ContextMap()["stage"] != "authorize" {
		t.Fatalf("fields = %v", entries[0].ContextMap())
	}
}
