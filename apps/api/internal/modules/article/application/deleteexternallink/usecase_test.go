package deleteexternallink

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

type articleStore struct {
	ports.ArticleStore
	article domain.Article
}

func (store articleStore) ByIDForUpdate(
	context.Context,
	domain.ArticleID,
) (domain.Article, error) {
	return store.article, nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(
	context.Context,
	domain.ArticleTypeID,
) (domain.ArticleType, error) {
	return store.articleType, nil
}

type linkStore struct {
	ports.ExternalLinkStore
	link    domain.ArticleExternalLink
	updated bool
}

func (store *linkStore) ByIDForUpdate(
	context.Context,
	domain.ArticleExternalLinkID,
) (domain.ArticleExternalLink, error) {
	return store.link, nil
}

func (store *linkStore) Update(
	_ context.Context,
	link domain.ArticleExternalLink,
) error {
	store.link, store.updated = link, true
	return nil
}

type auditAppender struct {
	event ports.AuditEvent
}

func (appender *auditAppender) Append(
	_ context.Context,
	event ports.AuditEvent,
) error {
	appender.event = event
	return nil
}

type permissionReader struct{}

func (permissionReader) GlobalRules(
	context.Context,
	domain.UserID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	_ domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{
		UserID:      userID,
		Global:      []ports.AuthorizationRule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
		RoleGlobal:  map[domain.RoleID][]ports.AuthorizationRule{},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser:   map[domain.ArticleLevelID][]ports.AuthorizationRule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type transactionManager struct{ active *bool }

func (manager transactionManager) Within(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	*manager.active = true
	defer func() { *manager.active = false }()
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.ArticleExternalLink) {
	t.Helper()
	now := time.Now().UTC()
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	userID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	linkID, _ := domain.NewArticleExternalLinkID(uuid.MustParse("00000000-0000-7000-8000-000000000005"))
	slug, _ := domain.NewSlug("getting-started")
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", true, true, true, now)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, userID, userID, now)
	link := domain.NewArticleExternalLink(
		linkID,
		articleID,
		"Drive folder",
		"https://drive.google.com/drive/folders/abc",
		userID,
		now,
	)
	return article, articleType, link
}

func TestExecuteSoftDeletesLinkAndAudits(t *testing.T) {
	article, articleType, link := fixture(t)
	links := &linkStore{link: link}
	audit := &auditAppender{}
	active := false
	now := time.Now().UTC()
	useCase := New(
		articleStore{article: article},
		links,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		transactionManager{active: &active},
		fixedClock{now: now},
	)

	err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   link.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			LinkID:    link.ID().UUID(),
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("transaction was left open")
	}
	if !links.updated || links.link.DeletedAt() == nil ||
		!links.link.DeletedAt().Equal(now) {
		t.Fatal("link was not soft-deleted")
	}
	if audit.event.Action != "article.external_link_deleted" {
		t.Fatalf("audit action = %q", audit.event.Action)
	}
}

func TestExecuteRejectsLinkFromAnotherArticle(t *testing.T) {
	article, articleType, link := fixture(t)
	links := &linkStore{link: link}
	audit := &auditAppender{}
	active := false
	useCase := New(
		articleStore{article: article},
		links,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		transactionManager{active: &active},
		fixedClock{now: time.Now().UTC()},
	)

	otherArticleID := uuid.MustParse("00000000-0000-7000-8000-000000000006")
	err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   link.CreatedBy().UUID(),
			ArticleID: otherArticleID,
			LinkID:    link.ID().UUID(),
		},
	)
	if !errors.Is(err, ports.ErrArticleExternalLinkNotFound) {
		t.Fatalf("error = %v, want ErrArticleExternalLinkNotFound", err)
	}
	if links.updated || audit.event.Action != "" {
		t.Fatal("a link from another article produced a write")
	}
}
