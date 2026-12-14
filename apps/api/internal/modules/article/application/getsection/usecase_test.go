package getsection

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type sectionStub struct {
	ports.SectionStore
	byID      domain.Section
	byIDErr   error
	bySlug    domain.Section
	bySlugErr error
	idCalls   int
	slugCalls int
	lastSlug  string
}

func (stub *sectionStub) ByID(context.Context, domain.SectionID) (domain.Section, error) {
	stub.idCalls++
	return stub.byID, stub.byIDErr
}

func (stub *sectionStub) BySlug(_ context.Context, slug domain.Slug) (domain.Section, error) {
	stub.slugCalls++
	stub.lastSlug = slug.String()
	return stub.bySlug, stub.bySlugErr
}

type allowedRules struct{ ports.AuthorizationReader }

func (allowedRules) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{
			Permission: permissions.SectionManage,
			Effect:     enums.PermissionEffectAllow,
		}},
	}, nil
}

func newTestCase(stub *sectionStub) *UseCase {
	return New(stub, authorize.NewChecker(allowedRules{}))
}

func newSectionFixture(t *testing.T) (domain.Section, string) {
	t.Helper()
	sectionID, _ := domain.NewSectionID(uuid.NewV7())
	slug, _ := domain.NewSlug("product")
	createdBy, _ := domain.NewUserID(uuid.NewV7())
	return domain.NewSection(
		sectionID,
		nil,
		"Product",
		slug,
		"",
		0,
		createdBy,
		time.Now(),
	), sectionID.String()
}

func TestExecuteResolvesIdentifierByShape(t *testing.T) {
	stored, storedID := newSectionFixture(t)

	t.Run("uuid loads by id", func(t *testing.T) {
		stub := &sectionStub{byID: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: storedID},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || stub.idCalls != 1 || stub.slugCalls != 0 {
			t.Fatalf("id=%q byID=%d bySlug=%d", result.ID().String(), stub.idCalls, stub.slugCalls)
		}
	})

	t.Run("slug loads by slug", func(t *testing.T) {
		stub := &sectionStub{bySlug: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: "product"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || stub.idCalls != 0 || stub.slugCalls != 1 {
			t.Fatalf("id=%q byID=%d bySlug=%d", result.ID().String(), stub.idCalls, stub.slugCalls)
		}
	})

	t.Run("missing uuid falls back to the slug", func(t *testing.T) {
		missing := uuid.NewV7().String()
		stub := &sectionStub{
			byIDErr: ports.ErrSectionNotFound,
			bySlug:  stored,
		}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: missing},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID().String() != storedID || stub.slugCalls != 1 || stub.lastSlug != missing {
			t.Fatalf("id=%q bySlug=%d slug=%q", result.ID().String(), stub.slugCalls, stub.lastSlug)
		}
	})

	t.Run("other failures do not fall back", func(t *testing.T) {
		cause := errors.New("connection reset")
		stub := &sectionStub{byIDErr: cause}
		_, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: storedID},
		)
		if !errors.Is(err, cause) {
			t.Fatalf("err = %v, want the load failure", err)
		}
		if stub.slugCalls != 0 {
			t.Fatal("a load failure must not trigger a second lookup")
		}
	})
}

func TestExecuteRejectsNilIdentifier(t *testing.T) {
	stub := &sectionStub{}
	_, err := newTestCase(stub).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Identifier: "00000000-0000-0000-0000-000000000000"},
	)
	if !errors.Is(err, ports.ErrSectionNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if stub.idCalls != 0 || stub.slugCalls != 0 {
		t.Fatal("a nil uuid must not reach the stores")
	}
}
