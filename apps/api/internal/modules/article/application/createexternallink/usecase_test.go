package createexternallink

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/linkcommon"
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
	created domain.ArticleExternalLink
}

func (store *linkStore) Create(
	_ context.Context,
	link domain.ArticleExternalLink,
) error {
	store.created = link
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

type fixedIDs struct{}

func (fixedIDs) NewUUID() uuid.UUID {
	return uuid.MustParse("00000000-0000-7000-8000-000000000099")
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.UserID) {
	t.Helper()
	now := time.Now().UTC()
	articleID, _ := domain.NewArticleID(uuid.MustParse("00000000-0000-7000-8000-000000000001"))
	typeID, _ := domain.NewArticleTypeID(uuid.MustParse("00000000-0000-7000-8000-000000000002"))
	levelID, _ := domain.NewArticleLevelID(uuid.MustParse("00000000-0000-7000-8000-000000000003"))
	userID, _ := domain.NewUserID(uuid.MustParse("00000000-0000-7000-8000-000000000004"))
	slug, _ := domain.NewSlug("getting-started")
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", true, true, true, now)
	article := domain.NewArticle(articleID, slug, typeID, levelID, nil, userID, userID, now)
	return article, articleType, userID
}

func TestExecuteCreatesNormalizedLinkAndAudits(t *testing.T) {
	article, articleType, userID := fixture(t)
	links := &linkStore{}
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
		fixedIDs{},
		fixedClock{now: now},
	)

	link, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   userID.UUID(),
			ArticleID: article.ID().UUID(),
			Label:     "  Drive folder ",
			URL:       "https://drive.google.com/drive/folders/abc",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if active {
		t.Fatal("transaction was left open")
	}
	if link.Label() != "Drive folder" ||
		link.URL() != "https://drive.google.com/drive/folders/abc" ||
		links.created.ID() != link.ID() {
		t.Fatalf("created link = %+v", link)
	}
	if audit.event.Action != "article.external_link_created" {
		t.Fatalf("audit action = %q", audit.event.Action)
	}
	if !audit.event.CreatedAt.Equal(now) {
		t.Fatalf("audit time = %v, want %v", audit.event.CreatedAt, now)
	}
}

func TestExecuteRejectsUnsafeLinkBeforeWriting(t *testing.T) {
	article, articleType, userID := fixture(t)
	links := &linkStore{}
	audit := &auditAppender{}
	active := false
	useCase := New(
		articleStore{article: article},
		links,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		transactionManager{active: &active},
		fixedIDs{},
		fixedClock{now: time.Now().UTC()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   userID.UUID(),
			ArticleID: article.ID().UUID(),
			Label:     "Drive folder",
			URL:       "javascript:alert(1)",
		},
	)
	if !errors.Is(err, linkcommon.ErrInvalidLinkURL) {
		t.Fatalf("error = %v, want ErrInvalidLinkURL", err)
	}
	if links.created.ID().UUID() != uuid.Nil() || audit.event.Action != "" {
		t.Fatal("an unsafe link produced a write or audit event")
	}
}
