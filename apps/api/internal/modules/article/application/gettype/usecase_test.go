package gettype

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

type catalogStub struct {
	ports.CatalogStore
	typeByID     domain.ArticleType
	typeByIDErr  error
	typeByKey    domain.ArticleType
	typeByKeyErr error
	byIDCalls    int
	byKeyCalls   int
	lastKey      string
}

func (stub *catalogStub) ArticleTypeByID(
	context.Context,
	domain.ArticleTypeID,
) (domain.ArticleType, error) {
	stub.byIDCalls++
	return stub.typeByID, stub.typeByIDErr
}

func (stub *catalogStub) ArticleTypeByKey(_ context.Context, key string) (domain.ArticleType, error) {
	stub.byKeyCalls++
	stub.lastKey = key
	return stub.typeByKey, stub.typeByKeyErr
}

type allowedRules struct{ ports.AuthorizationReader }

func (allowedRules) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{
			Permission: permissions.ArticleTypeManage,
			Effect:     enums.PermissionEffectAllow,
		}},
	}, nil
}

func newTestCase(stub *catalogStub) *UseCase {
	return New(stub, authorize.NewChecker(allowedRules{}))
}

func TestExecuteResolvesIdentifierByShape(t *testing.T) {
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	key, _ := domain.ValidateCatalogKey("guide")
	stored := domain.NewArticleType(typeID, key, "Guide", "", false, false, false, time.Now())

	t.Run("uuid loads by id", func(t *testing.T) {
		stub := &catalogStub{typeByID: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: typeID.String()},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != typeID || stub.byIDCalls != 1 || stub.byKeyCalls != 0 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), stub.byIDCalls, stub.byKeyCalls)
		}
	})

	t.Run("key loads by key", func(t *testing.T) {
		stub := &catalogStub{typeByKey: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: "guide"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != typeID || stub.byIDCalls != 0 || stub.byKeyCalls != 1 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), stub.byIDCalls, stub.byKeyCalls)
		}
	})

	t.Run("missing uuid falls back to the key", func(t *testing.T) {
		missing := uuid.NewV7().String()
		stub := &catalogStub{
			typeByIDErr: ports.ErrArticleTypeNotFound,
			typeByKey:   stored,
		}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: missing},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != typeID || stub.byKeyCalls != 1 || stub.lastKey != missing {
			t.Fatalf("id=%q byKey=%d key=%q", result.ID().String(), stub.byKeyCalls, stub.lastKey)
		}
	})

	t.Run("other failures do not fall back", func(t *testing.T) {
		cause := errors.New("connection reset")
		stub := &catalogStub{typeByIDErr: cause}
		_, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: typeID.String()},
		)
		if !errors.Is(err, cause) {
			t.Fatalf("err = %v, want the load failure", err)
		}
		if stub.byKeyCalls != 0 {
			t.Fatal("a load failure must not trigger a second lookup")
		}
	})
}

func TestExecuteRejectsNilIdentifier(t *testing.T) {
	stub := &catalogStub{}
	_, err := newTestCase(stub).Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), Identifier: "00000000-0000-0000-0000-000000000000"},
	)
	if !errors.Is(err, ports.ErrArticleTypeNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if stub.byIDCalls != 0 || stub.byKeyCalls != 0 {
		t.Fatal("a nil uuid must not reach the stores")
	}
}
