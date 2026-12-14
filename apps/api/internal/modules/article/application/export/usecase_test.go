package exportarticle

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type articleStore struct {
	ports.ArticleStore
	article domain.Article
}

func (store articleStore) ByID(context.Context, domain.ArticleID) (domain.Article, error) {
	return store.article, nil
}

type versionStore struct {
	ports.VersionStore
	versions map[domain.VersionID]domain.Version
	loaded   domain.VersionID
}

func (store *versionStore) ByID(_ context.Context, id domain.VersionID) (domain.Version, error) {
	store.loaded = id
	return store.versions[id], nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	return store.articleType, nil
}

type permissionReader struct{ permissions map[string]bool }

func (reader permissionReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	return ports.AuthorizationActor{}, nil
}

func (reader permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	_ domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	rules := make([]ports.AuthorizationRule, 0, len(reader.permissions))
	for permission, allowed := range reader.permissions {
		if allowed {
			rules = append(rules, ports.AuthorizationRule{Permission: permission, Effect: enums.PermissionEffectAllow})
		}
	}
	return ports.AuthorizationActor{
		UserID:      userID,
		Global:      rules,
		RoleGlobal:  map[domain.RoleID][]ports.AuthorizationRule{},
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser:   map[domain.ArticleLevelID][]ports.AuthorizationRule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type exporter struct {
	called  bool
	options ports.ExportOptions
}

func (value *exporter) Export(
	_ context.Context,
	_ domain.Article,
	_ domain.Version,
	_ domain.ExportFormat,
	options ports.ExportOptions,
) (ports.ExportedFile, error) {
	value.called = true
	value.options = options
	return ports.ExportedFile{Data: []byte("export"), Filename: "article.txt", ContentType: "text/plain"}, nil
}

type contributorStore struct {
	ports.ContributorStore
	contributors []domain.Contributor
	labels       map[domain.UserID]string
}

func (store contributorStore) ListByArticle(context.Context, domain.ArticleID) ([]domain.Contributor, error) {
	return store.contributors, nil
}

func (store contributorStore) LabelsByUserIDs(
	context.Context,
	[]domain.UserID,
) (map[domain.UserID]string, error) {
	return store.labels, nil
}

type auditAppender struct{ events []ports.AuditEvent }

func (appender *auditAppender) Append(_ context.Context, event ports.AuditEvent) error {
	appender.events = append(appender.events, event)
	return nil
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

var _ clock.Clock = fixedClock{}

func TestExecuteExportsEffectiveDraftAndAudits(t *testing.T) {
	article, articleType, version := useCaseFixture(t, false)
	versions := &versionStore{versions: map[domain.VersionID]domain.Version{version.ID(): version}}
	exporter := &exporter{}
	audit := &auditAppender{}
	contributorID, _ := domain.NewUserID(uuid.NewV7())
	useCase := New(
		articleStore{article: article},
		versions,
		catalogStore{articleType: articleType},
		contributorStore{
			contributors: []domain.Contributor{domain.NewContributor(contributorID, time.Now(), time.Now())},
			labels:       map[domain.UserID]string{contributorID: "Writer Name"},
		},
		authorize.NewChecker(
			permissionReader{
				permissions: map[string]bool{permissions.ArticleView: true, permissions.ArticleExport: true},
			},
		),
		exporter,
		audit,
		fixedClock{now: time.Now()},
	)

	file, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   uuid.NewV7(),
			ArticleID: article.ID().UUID(),
			Format:    domain.ExportFormatPDF,
			Language:  "es-MX,es;q=0.9",
			Timezone:  "America/Mexico_City",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(file.Data) != "export" || !exporter.called || versions.loaded != version.ID() || len(audit.events) != 1 ||
		audit.events[0].Action != "article.exported" {
		t.Fatalf("file=%#v loaded=%s events=%#v", file, versions.loaded.String(), audit.events)
	}
	if exporter.options.Language != "es" || exporter.options.Location.String() != "America/Mexico_City" ||
		len(exporter.options.Contributors) != 1 || exporter.options.Contributors[0] != "Writer Name" {
		t.Fatalf("options=%#v", exporter.options)
	}
}

func TestExecuteHidesArticleWithoutView(t *testing.T) {
	article, articleType, version := useCaseFixture(t, false)
	exporter := &exporter{}
	useCase := New(
		articleStore{article: article},
		&versionStore{versions: map[domain.VersionID]domain.Version{version.ID(): version}},
		catalogStore{articleType: articleType},
		contributorStore{},
		authorize.NewChecker(permissionReader{permissions: map[string]bool{permissions.ArticleExport: true}}),
		exporter,
		&auditAppender{},
		fixedClock{},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), ArticleID: article.ID().UUID(), Format: domain.ExportFormatPDF},
	)
	if !errors.Is(err, ports.ErrArticleNotFound) || exporter.called {
		t.Fatalf("error=%v exporter.called=%v", err, exporter.called)
	}
}

func TestExecuteRequiresExportPermission(t *testing.T) {
	article, articleType, version := useCaseFixture(t, false)
	exporter := &exporter{}
	useCase := New(
		articleStore{article: article},
		&versionStore{versions: map[domain.VersionID]domain.Version{version.ID(): version}},
		catalogStore{articleType: articleType},
		contributorStore{},
		authorize.NewChecker(permissionReader{permissions: map[string]bool{permissions.ArticleView: true}}),
		exporter,
		&auditAppender{},
		fixedClock{},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{ActorID: uuid.NewV7(), ArticleID: article.ID().UUID(), Format: domain.ExportFormatPDF},
	)
	if !errors.Is(err, authorize.ErrForbidden) || exporter.called {
		t.Fatalf("error=%v exporter.called=%v", err, exporter.called)
	}
}

func TestExecuteUsesPublishedVersionUnlessActorCanEdit(t *testing.T) {
	article, articleType, draft, published := publishedFixture(t)
	tests := []struct {
		name        string
		permissions map[string]bool
		want        domain.VersionID
	}{
		{
			name:        "reader",
			permissions: map[string]bool{permissions.ArticleView: true, permissions.ArticleExport: true},
			want:        published.ID(),
		},
		{
			name: "editor",
			permissions: map[string]bool{
				permissions.ArticleView:   true,
				permissions.ArticleExport: true,
				permissions.ArticleEdit:   true,
			},
			want: draft.ID(),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			versions := &versionStore{
				versions: map[domain.VersionID]domain.Version{draft.ID(): draft, published.ID(): published},
			}
			useCase := New(
				articleStore{article: article},
				versions,
				catalogStore{articleType: articleType},
				contributorStore{},
				authorize.NewChecker(permissionReader{permissions: test.permissions}),
				&exporter{},
				&auditAppender{},
				fixedClock{},
			)
			_, err := useCase.Execute(
				context.Background(),
				Command{
					ActorID:   uuid.NewV7(),
					ArticleID: article.ID().UUID(),
					Format:    domain.ExportFormatPlainText,
				},
			)
			if err != nil {
				t.Fatal(err)
			}
			if versions.loaded != test.want {
				t.Fatalf("loaded=%s want=%s", versions.loaded.String(), test.want.String())
			}
		})
	}
}

func useCaseFixture(t *testing.T, requiresPublication bool) (domain.Article, domain.ArticleType, domain.Version) {
	t.Helper()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	slug, _ := domain.NewSlug("export-use-case")
	versionID, _ := domain.NewVersionID(uuid.NewV7())
	now := time.Now()
	article := domain.RehydrateArticle(
		articleID,
		slug,
		typeID,
		levelID,
		nil,
		userID,
		userID,
		nil,
		&versionID,
		0,
		now,
		now,
		nil,
		nil,
	)
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, requiresPublication, now)
	title, _ := domain.NewTitle("Export")
	version, err := domain.NewVersion(
		versionID,
		articleID,
		1,
		title,
		[]byte(`{"type":"doc","content":[]}`),
		"text",
		enums.ArticleVersionStatusDraft,
		userID,
		userID,
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	return article, articleType, version
}

func publishedFixture(t *testing.T) (domain.Article, domain.ArticleType, domain.Version, domain.Version) {
	t.Helper()
	article, articleType, draft := useCaseFixture(t, true)
	publishedID, _ := domain.NewVersionID(uuid.NewV7())
	now := time.Now()
	title, _ := domain.NewTitle("Published export")
	published, err := domain.NewVersion(
		publishedID,
		article.ID(),
		1,
		title,
		[]byte(`{"type":"doc","content":[]}`),
		"published",
		enums.ArticleVersionStatusPublished,
		article.CreatedBy(),
		article.CreatedBy(),
		now,
	)
	if err != nil {
		t.Fatal(err)
	}
	draftID := draft.ID()
	article = domain.RehydrateArticle(
		article.ID(),
		article.Slug(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
		article.SectionID(),
		article.CreatedBy(),
		article.OwnerID(),
		&publishedID,
		&draftID,
		0,
		article.CreatedAt(),
		article.UpdatedAt(),
		nil,
		nil,
	)
	return article, articleType, draft, published
}
