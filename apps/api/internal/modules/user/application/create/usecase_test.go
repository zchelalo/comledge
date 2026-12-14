package create

import (
	"context"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type createUserStore struct {
	ports.UserStore
	existing     domain.User
	lookupErr    error
	passwordHash string
}

func (store createUserStore) ByEmailIncludingDeleted(
	context.Context,
	domain.Email,
) (domain.User, error) {
	return store.existing, store.lookupErr
}

func (store *createUserStore) Create(
	_ context.Context,
	_ domain.User,
	passwordHash string,
) error {
	store.passwordHash = passwordHash
	return nil
}

type createAuthorizationReader struct{}

func (createAuthorizationReader) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationGrants, error) {
	return ports.AuthorizationGrants{
		Direct: []ports.AuthorizationRule{
			{Key: "user.manage", Effect: enums.PermissionEffectAllow},
		},
		Roles: map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type createAudit struct{ events []ports.AuditEvent }

func (audit *createAudit) Append(_ context.Context, event ports.AuditEvent) error {
	audit.events = append(audit.events, event)
	return nil
}

type createTransactions struct{}

func (createTransactions) Within(ctx context.Context, execute func(context.Context) error) error {
	return execute(ctx)
}

type createHasher struct{ plainText string }

func (hasher *createHasher) Hash(_ context.Context, plainText string) (string, error) {
	hasher.plainText = plainText
	return "stored-hash", nil
}

func (*createHasher) Compare(context.Context, string, string) error { return nil }

type createIDs struct{ id uuid.UUID }

func (ids createIDs) NewUUID() uuid.UUID { return ids.id }

type createClock struct{ now time.Time }

func (clock createClock) Now() time.Time { return clock.now }

func TestExecuteRejectsEmailOwnedByDeactivatedUser(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	existingID, _ := domain.NewUserID(uuid.NewV7())
	email, _ := domain.NewEmail("inactive@example.com")
	existing := domain.NewUser(existingID, email, now)
	existing.SoftDelete(now)
	actorID := uuid.NewV7()
	useCase := New(
		&createUserStore{existing: existing},
		nil,
		nil,
		nil,
		authorize.NewChecker(createAuthorizationReader{}),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:       actorID,
			Email:         email.String(),
			FirstName:     "Inactive",
			FirstLastName: "User",
		},
	)
	if err != ports.ErrEmailBelongsToDeactivatedUser {
		t.Fatalf("Execute() error = %v, want %v", err, ports.ErrEmailBelongsToDeactivatedUser)
	}
}

func TestExecuteDoesNotIncludeGeneratedPasswordInAuditMetadata(t *testing.T) {
	now := time.Unix(1_700_000_000, 0).UTC()
	store := &createUserStore{lookupErr: ports.ErrUserNotFound}
	audit := &createAudit{}
	hasher := &createHasher{}
	userID := uuid.NewV7()
	useCase := New(
		store,
		nil,
		nil,
		nil,
		authorize.NewChecker(createAuthorizationReader{}),
		nil,
		audit,
		createTransactions{},
		hasher,
		createIDs{id: userID},
		createClock{now: now},
	)

	result, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:       uuid.NewV7(),
			Email:         "new@example.com",
			FirstName:     "New",
			FirstLastName: "User",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if result.GeneratedPassword == "" || result.GeneratedPassword != hasher.plainText {
		t.Fatal("generated password was not returned only to the caller")
	}
	if store.passwordHash != "stored-hash" {
		t.Fatalf("stored password hash = %q", store.passwordHash)
	}
	for _, event := range audit.events {
		if strings.Contains(string(event.Metadata), result.GeneratedPassword) {
			t.Fatalf("audit metadata contains generated password: %s", event.Metadata)
		}
	}
}
