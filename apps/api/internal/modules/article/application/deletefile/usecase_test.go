package deletefile

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type articleStore struct {
	ports.ArticleStore
	article domain.Article
}

func (store articleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	return store.article, nil
}

type catalogStore struct {
	ports.CatalogStore
	articleType domain.ArticleType
}

func (store catalogStore) ArticleTypeByID(context.Context, domain.ArticleTypeID) (domain.ArticleType, error) {
	return store.articleType, nil
}

type fileStore struct {
	ports.FileStore
	file    domain.ArticleFile
	updated bool
}

func (store *fileStore) ByIDForUpdate(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	return store.file, nil
}

func (store *fileStore) Update(_ context.Context, file domain.ArticleFile) error {
	store.file, store.updated = file, true
	return nil
}

type referenceStore struct {
	ports.VersionReferenceStore
	referenced bool
}

func (store referenceStore) ReferencesFile(
	context.Context,
	domain.ArticleID,
	domain.ArticleFileID,
) (bool, error) {
	return store.referenced, nil
}

type permissionReader struct{}

func (permissionReader) GlobalRules(context.Context, domain.UserID) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (permissionReader) TypeLevelRules(
	context.Context,
	domain.UserID,
	domain.ArticleTypeID,
	domain.ArticleLevelID,
) (authorize.Actor, error) {
	return authorize.Actor{}, nil
}

func (permissionReader) ArticleRules(
	_ context.Context,
	userID domain.UserID,
	_ domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (authorize.Actor, error) {
	return authorize.Actor{
		UserID:      userID,
		Global:      []authorize.Rule{{Permission: permissions.SystemAdmin, Effect: enums.PermissionEffectAllow}},
		RoleGlobal:  map[domain.RoleID][]authorize.Rule{},
		ArticleUser: map[domain.ArticleID][]authorize.Rule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]authorize.Rule{},
		TypeUser:    map[domain.ArticleTypeID][]authorize.Rule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]authorize.Rule{},
		LevelUser:   map[domain.ArticleLevelID][]authorize.Rule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]authorize.Rule{},
	}, nil
}

type storage struct {
	transactionActive *bool
	deletedInTx       bool
	deleteCalls       int
}

func (*storage) PresignUpload(context.Context, string, string, time.Duration, bool) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (*storage) PresignDownload(context.Context, string, time.Duration, bool, string) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (*storage) Exists(context.Context, string) (bool, error) { return false, nil }

func (*storage) Stat(context.Context, string) (sharedstorage.ObjectInfo, bool, error) {
	return sharedstorage.ObjectInfo{}, false, nil
}

func (*storage) Get(context.Context, string, int64) (sharedstorage.Object, error) {
	return sharedstorage.Object{}, nil
}

func (storage *storage) Delete(context.Context, string) error {
	storage.deleteCalls++
	storage.deletedInTx = storage.transactionActive != nil && *storage.transactionActive
	return nil
}

type auditAppender struct{ events int }

func (appender *auditAppender) Append(context.Context, ports.AuditEvent) error {
	appender.events++
	return nil
}

type transactionManager struct{ active *bool }

func (manager transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	*manager.active = true
	defer func() { *manager.active = false }()
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

func TestExecuteDeletesObjectAfterTransaction(t *testing.T) {
	article, articleType, file := fixture(t)
	active := false
	files := &fileStore{file: file}
	objects := &storage{transactionActive: &active}
	audit := &auditAppender{}
	useCase := New(
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		objects,
		audit,
		referenceStore{},
		transactionManager{active: &active},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: article.CreatedBy().UUID(), ArticleID: article.ID().UUID(), FileID: file.ID().UUID()},
	)
	if err != nil {
		t.Fatal(err)
	}
	if objects.deletedInTx || objects.deleteCalls != 1 || !files.updated || audit.events != 1 {
		t.Fatalf(
			"deletedInTx=%v calls=%d updated=%v audit=%d",
			objects.deletedInTx,
			objects.deleteCalls,
			files.updated,
			audit.events,
		)
	}
	if files.file.Status() != enums.ArticleFileStatusDeleted {
		t.Fatalf("status=%s", files.file.Status())
	}
}

func TestExecuteRejectsFileReferencedByRetainedVersion(t *testing.T) {
	article, articleType, file := fixture(t)
	active := false
	files := &fileStore{file: file}
	objects := &storage{transactionActive: &active}
	audit := &auditAppender{}
	useCase := New(
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		objects,
		audit,
		referenceStore{referenced: true},
		transactionManager{active: &active},
		fixedClock{now: time.Now()},
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: article.CreatedBy().UUID(), ArticleID: article.ID().UUID(), FileID: file.ID().UUID()},
	)
	if !errors.Is(err, ErrFileReferenced) {
		t.Fatalf("err=%v", err)
	}
	if files.updated || objects.deleteCalls != 0 || audit.events != 0 {
		t.Fatalf(
			"updated=%v calls=%d audit=%d",
			files.updated,
			objects.deleteCalls,
			audit.events,
		)
	}
}

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.ArticleFile) {
	t.Helper()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	slug, _ := domain.NewSlug("delete-file")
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
		nil,
		0,
		now,
		now,
		nil,
		nil,
	)
	articleType := domain.NewArticleType(typeID, "guide", "Guide", "", false, false, false, now)
	file := domain.NewArticleFile(
		fileID,
		articleID,
		"image.png",
		"articles/image.png",
		"image/png",
		10,
		"s3",
		userID,
		false,
		now,
	)
	file.MarkAvailable(now)
	return article, articleType, file
}
