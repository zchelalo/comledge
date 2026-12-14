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

func (permissionReader) GlobalRules(context.Context, domain.UserID) (ports.AuthorizationActor, error) {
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

type auditAppender struct{ events int }

func (appender *auditAppender) Append(context.Context, ports.AuditEvent) error {
	appender.events++
	return nil
}

type transactionManager struct {
	active *bool
}

func (manager transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	*manager.active = true
	defer func() { *manager.active = false }()
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

func TestExecuteSchedulesObjectDeletionInsideTransaction(t *testing.T) {
	article, articleType, file := fixture(t)
	now := time.Now().UTC()
	active := false
	files := &fileStore{file: file}
	audit := &auditAppender{}
	transactions := transactionManager{active: &active}
	useCase := New(
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		referenceStore{},
		transactions,
		fixedClock{now: now},
		15*time.Minute,
	)

	if err := useCase.Execute(
		context.Background(),
		Command{ActorID: article.CreatedBy().UUID(), ArticleID: article.ID().UUID(), FileID: file.ID().UUID()},
	); err != nil {
		t.Fatal(err)
	}
	if !files.updated || audit.events != 1 {
		t.Fatalf("updated=%v audit=%d", files.updated, audit.events)
	}
	if files.file.Status() != enums.ArticleFileStatusDeleted {
		t.Fatalf("status=%s", files.file.Status())
	}
	scheduled := files.file.StorageDeleteAfter()
	if scheduled == nil || !scheduled.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("storage_delete_after=%v", scheduled)
	}
	if files.file.StorageDeletedAt() != nil {
		t.Fatalf("storage_deleted_at=%v", files.file.StorageDeletedAt())
	}
}

func TestExecuteRejectsFileReferencedByRetainedVersion(t *testing.T) {
	article, articleType, file := fixture(t)
	active := false
	files := &fileStore{file: file}
	audit := &auditAppender{}
	useCase := New(
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		referenceStore{referenced: true},
		transactionManager{active: &active},
		fixedClock{now: time.Now()},
		15*time.Minute,
	)

	err := useCase.Execute(
		context.Background(),
		Command{ActorID: article.CreatedBy().UUID(), ArticleID: article.ID().UUID(), FileID: file.ID().UUID()},
	)
	if !errors.Is(err, ErrFileReferenced) {
		t.Fatalf("err=%v", err)
	}
	if files.updated || audit.events != 0 {
		t.Fatalf("updated=%v audit=%d", files.updated, audit.events)
	}
}

func TestExecuteKeepsDeletedFileIdempotent(t *testing.T) {
	article, articleType, file := fixture(t)
	file.SoftDelete(time.Now().UTC())
	active := false
	files := &fileStore{file: file}
	audit := &auditAppender{}
	useCase := New(
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		audit,
		referenceStore{},
		transactionManager{active: &active},
		fixedClock{now: time.Now()},
		15*time.Minute,
	)

	if err := useCase.Execute(
		context.Background(),
		Command{ActorID: article.CreatedBy().UUID(), ArticleID: article.ID().UUID(), FileID: file.ID().UUID()},
	); err != nil {
		t.Fatal(err)
	}
	if files.updated || audit.events != 0 {
		t.Fatalf("a no-op deletion must not update or audit: updated=%v audit=%d", files.updated, audit.events)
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
