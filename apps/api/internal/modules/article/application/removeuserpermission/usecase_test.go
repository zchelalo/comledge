package removeuserpermission

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type catalogSpy struct{}

func (catalogSpy) CreateArticleType(context.Context, domain.ArticleType) error { return nil }

func (catalogSpy) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	return domain.ArticleType{}, nil
}

func (catalogSpy) ArticleTypeByKey(context.Context, string) (domain.ArticleType, error) {
	return domain.ArticleType{}, nil
}

func (catalogSpy) ArticleTypeByIDForUpdate(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	return domain.ArticleType{}, nil
}

func (catalogSpy) UpdateArticleType(context.Context, domain.ArticleType) error { return nil }

func (catalogSpy) CreateArticleLevel(context.Context, domain.ArticleLevel) error { return nil }

func (catalogSpy) ArticleLevelByID(context.Context, domain.ArticleLevelID) (domain.ArticleLevel, error) {
	return domain.ArticleLevel{}, nil
}

func (catalogSpy) ArticleLevelByKey(context.Context, string) (domain.ArticleLevel, error) {
	return domain.ArticleLevel{}, nil
}

func (catalogSpy) ArticleLevelByIDForUpdate(context.Context, domain.ArticleLevelID) (domain.ArticleLevel, error) {
	return domain.ArticleLevel{}, nil
}

func (catalogSpy) UpdateArticleLevel(context.Context, domain.ArticleLevel) error { return nil }

func (catalogSpy) ListArticleTypes(context.Context, string, string, int32) ([]domain.ArticleType, string, string, error) {
	return nil, "", "", nil
}

func (catalogSpy) ListArticleLevels(context.Context, string, string, int32) ([]domain.ArticleLevel, string, string, error) {
	return nil, "", "", nil
}

func TestNewAssignsCatalog(t *testing.T) {
	catalog := catalogSpy{}
	useCase := New(nil, catalog, nil, nil, nil, nil, nil, nil)

	if useCase.catalog != catalog {
		t.Fatal("remove user permission use case did not retain catalog dependency")
	}
}

var _ ports.CatalogStore = catalogSpy{}

type removeArticleStore struct {
	ports.ArticleStore
	article domain.Article
}

func (store removeArticleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	return store.article, nil
}

type removePermissionStore struct {
	ports.PermissionStore
	changed bool
}

func (store removePermissionStore) RemoveUserPermission(
	context.Context,
	domain.ArticleID,
	domain.UserID,
	domain.PermissionID,
) (bool, error) {
	return store.changed, nil
}

type removeReader struct{}

func (removeReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{Global: []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: "allow"}}}, nil
}

func (removeReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (removeReader) ArticleRules(
	context.Context,
	domain.UserID,
	domain.ArticleID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{Global: []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: "allow"}}}, nil
}

type removePermissionRefs struct{}

func (removePermissionRefs) KeyByID(context.Context, domain.PermissionID) (string, error) {
	return permissions.ArticleManagePermissions, nil
}

type removeTx struct{}

func (removeTx) Within(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type removeClock struct{}

func (removeClock) Now() time.Time { return time.Unix(0, 0) }

type removeAudit struct{ calls int }

func (audit *removeAudit) Append(context.Context, ports.AuditEvent) error {
	audit.calls++
	return nil
}

func TestExecuteNoOpDoesNotAppendAudit(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	sectionID, _ := domain.NewSectionID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, &sectionID, actorID, actorID, time.Unix(0, 0))
	catalog := catalogSpy{}
	audit := &removeAudit{}
	useCase := New(
		removeArticleStore{article: article},
		catalog,
		removePermissionStore{},
		removePermissionRefs{},
		authorize.NewChecker(removeReader{}),
		audit,
		removeTx{},
		removeClock{},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: actorID.UUID(), ArticleID: articleID.UUID(), UserID: uuid.NewV7(), PermissionID: uuid.NewV7()},
	)
	if err != nil {
		t.Fatal(err)
	}
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestExecuteAppendsAuditWhenPermissionIsRemoved(t *testing.T) {
	actorID, _ := domain.NewUserID(uuid.NewV7())
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	sectionID, _ := domain.NewSectionID(uuid.NewV7())
	slug, _ := domain.NewSlug("article")
	article := domain.NewArticle(articleID, slug, typeID, levelID, &sectionID, actorID, actorID, time.Unix(0, 0))
	audit := &removeAudit{}
	useCase := New(
		removeArticleStore{article: article},
		catalogSpy{},
		removePermissionStore{changed: true},
		removePermissionRefs{},
		authorize.NewChecker(removeReader{}),
		audit,
		removeTx{},
		removeClock{},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:      actorID.UUID(),
			ArticleID:    articleID.UUID(),
			UserID:       uuid.NewV7(),
			PermissionID: uuid.NewV7(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
}

var (
	_ clock.Clock = removeClock{}
	_ tx.Manager  = removeTx{}
)
