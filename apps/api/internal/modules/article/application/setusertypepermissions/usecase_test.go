package setusertypepermissions

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type permissionReferences struct{ key string }

func (references permissionReferences) KeyByID(context.Context, domain.PermissionID) (string, error) {
	return references.key, nil
}

type allowReader struct{}

func (allowReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return adminActor(), nil
}

func (allowReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return adminActor(), nil
}

func (allowReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return adminActor(), nil
}

func adminActor() ports.AuthorizationActor {
	return ports.AuthorizationActor{Global: []ports.AuthorizationRule{{
		Permission: permissions.SystemAdmin,
		Effect:     enums.PermissionEffectAllow,
	}}}
}

type catalogStoreStub struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStoreStub) ArticleTypeByIDForUpdate(
	context.Context,
	domain.ArticleTypeID,
) (domain.ArticleType, error) {
	return store.articleType, nil
}

type userReferenceStub struct{ ports.UserReferenceRepository }

func (userReferenceStub) Lock(context.Context, domain.UserID) error { return nil }

type permissionStoreStub struct {
	ports.ScopedPermissionStore
	grants []domain.ScopedPermission
}

func (store *permissionStoreStub) SetUserTypePermission(
	_ context.Context,
	grant domain.ScopedPermission,
) (bool, error) {
	store.grants = append(store.grants, grant)
	return true, nil
}

type auditAppenderStub struct {
	ports.AuditAppender
	events []ports.AuditEvent
}

func (appender *auditAppenderStub) Append(_ context.Context, event ports.AuditEvent) error {
	appender.events = append(appender.events, event)
	return nil
}

type transactionRecorder struct{ calls int }

func (manager *transactionRecorder) Within(ctx context.Context, callback func(context.Context) error) error {
	manager.calls++
	return callback(ctx)
}

var _ tx.Manager = (*transactionRecorder)(nil)

type countingClock struct {
	now   time.Time
	calls int
}

func (clock *countingClock) Now() time.Time {
	clock.calls++
	return clock.now
}

func TestExecuteUsesOneTimestampForGrantsAndEvents(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now)
	store := &permissionStoreStub{}
	audit := &auditAppenderStub{}
	clock := &countingClock{now: now}
	useCase := New(
		store,
		permissionReferences{key: permissions.ArticleView},
		userReferenceStub{},
		catalogStoreStub{articleType: articleType},
		authorize.NewChecker(allowReader{}),
		audit,
		&transactionRecorder{},
		clock,
	)

	err := useCase.Execute(context.Background(), Command{
		ActorID: uuid.NewV7(),
		TypeID:  typeID.UUID(),
		UserID:  uuid.NewV7(),
		Grants: []Grant{
			{PermissionID: uuid.NewV7(), Effect: enums.PermissionEffectAllow},
			{PermissionID: uuid.NewV7(), Effect: enums.PermissionEffectDeny},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if clock.calls != 1 {
		t.Fatalf("clock calls = %d, want 1", clock.calls)
	}
	if len(store.grants) != 2 || len(audit.events) != 2 {
		t.Fatalf("grants=%d events=%d", len(store.grants), len(audit.events))
	}
	for index, grant := range store.grants {
		if !grant.CreatedAt().Equal(now) || !grant.UpdatedAt().Equal(now) {
			t.Fatalf("grant %d timestamps = %s/%s, want %s", index, grant.CreatedAt(), grant.UpdatedAt(), now)
		}
		if !audit.events[index].CreatedAt.Equal(now) {
			t.Fatalf("event %d timestamp = %s, want %s", index, audit.events[index].CreatedAt, now)
		}
	}
}

func TestPrepareUsesProvidedTimestampWithoutReadingClock(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	clock := &countingClock{now: now.Add(time.Hour)}
	useCase := New(
		nil,
		permissionReferences{key: permissions.ArticleView},
		nil,
		nil,
		nil,
		nil,
		&transactionRecorder{},
		clock,
	)
	actor, _ := domain.NewUserID(uuid.NewV7())
	target, _ := domain.NewUserID(uuid.NewV7())
	scope, _ := domain.NewArticleTypeID(uuid.NewV7())

	values, err := useCase.prepare(
		context.Background(),
		actor,
		target,
		scope,
		[]Grant{
			{PermissionID: uuid.NewV7(), Effect: enums.PermissionEffectAllow},
			{PermissionID: uuid.NewV7(), Effect: enums.PermissionEffectDeny},
		},
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	if clock.calls != 0 {
		t.Fatalf("prepare clock calls = %d, want 0", clock.calls)
	}
	if len(values) != 2 {
		t.Fatalf("values = %d, want 2", len(values))
	}
	for _, value := range values {
		if !value.grant.CreatedAt().Equal(now) || !value.grant.UpdatedAt().Equal(now) {
			t.Fatalf(
				"grant timestamps = %s/%s, want %s",
				value.grant.CreatedAt(),
				value.grant.UpdatedAt(),
				now,
			)
		}
	}
}
