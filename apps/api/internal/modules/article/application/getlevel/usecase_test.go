package getlevel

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
	levelByID     domain.ArticleLevel
	levelByIDErr  error
	levelByKey    domain.ArticleLevel
	levelByKeyErr error
	byIDCalls     int
	byKeyCalls    int
	lastKey       string
}

func (stub *catalogStub) ArticleLevelByID(
	context.Context,
	domain.ArticleLevelID,
) (domain.ArticleLevel, error) {
	stub.byIDCalls++
	return stub.levelByID, stub.levelByIDErr
}

func (stub *catalogStub) ArticleLevelByKey(_ context.Context, key string) (domain.ArticleLevel, error) {
	stub.byKeyCalls++
	stub.lastKey = key
	return stub.levelByKey, stub.levelByKeyErr
}

type allowedRules struct{ ports.AuthorizationReader }

func (allowedRules) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		Global: []ports.AuthorizationRule{{
			Permission: permissions.ArticleLevelManage,
			Effect:     enums.PermissionEffectAllow,
		}},
	}, nil
}

func newTestCase(stub *catalogStub) *UseCase {
	return New(stub, authorize.NewChecker(allowedRules{}))
}

func TestExecuteResolvesIdentifierByShape(t *testing.T) {
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	key, _ := domain.ValidateCatalogKey("advanced")
	stored := domain.NewArticleLevel(levelID, key, "Advanced", "", 1, time.Now())

	t.Run("uuid loads by id", func(t *testing.T) {
		stub := &catalogStub{levelByID: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: levelID.String()},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != levelID || stub.byIDCalls != 1 || stub.byKeyCalls != 0 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), stub.byIDCalls, stub.byKeyCalls)
		}
	})

	t.Run("key loads by key", func(t *testing.T) {
		stub := &catalogStub{levelByKey: stored}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: "advanced"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != levelID || stub.byIDCalls != 0 || stub.byKeyCalls != 1 {
			t.Fatalf("id=%q byID=%d byKey=%d", result.ID().String(), stub.byIDCalls, stub.byKeyCalls)
		}
	})

	t.Run("missing uuid falls back to the key", func(t *testing.T) {
		missing := uuid.NewV7().String()
		stub := &catalogStub{
			levelByIDErr: ports.ErrArticleLevelNotFound,
			levelByKey:   stored,
		}
		result, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: missing},
		)
		if err != nil {
			t.Fatal(err)
		}
		if result.ID() != levelID || stub.byKeyCalls != 1 || stub.lastKey != missing {
			t.Fatalf("id=%q byKey=%d key=%q", result.ID().String(), stub.byKeyCalls, stub.lastKey)
		}
	})

	t.Run("other failures do not fall back", func(t *testing.T) {
		cause := errors.New("connection reset")
		stub := &catalogStub{levelByIDErr: cause}
		_, err := newTestCase(stub).Execute(
			context.Background(),
			Command{ActorID: uuid.NewV7(), Identifier: levelID.String()},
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
	if !errors.Is(err, ports.ErrArticleLevelNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if stub.byIDCalls != 0 || stub.byKeyCalls != 0 {
		t.Fatal("a nil uuid must not reach the stores")
	}
}
