package confirmupload

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/filecommon"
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

func (store articleStore) ByID(context.Context, domain.ArticleID) (domain.Article, error) {
	return store.article, nil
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
	updates int
}

func (store *fileStore) ByID(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	return store.file, nil
}

func (store *fileStore) ByIDForUpdate(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	return store.file, nil
}

func (store *fileStore) Update(_ context.Context, file domain.ArticleFile) error {
	store.file = file
	store.updates++
	return nil
}

type permissionReader struct{ allowed map[string]bool }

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
	articleID domain.ArticleID,
	_ domain.ArticleTypeID,
	_ domain.ArticleLevelID,
) (ports.AuthorizationActor, error) {
	rules := []ports.AuthorizationRule{}
	for permission, allowed := range reader.allowed {
		if allowed {
			rules = append(rules, ports.AuthorizationRule{Permission: permission, Effect: enums.PermissionEffectAllow})
		}
	}
	return ports.AuthorizationActor{
		UserID:      userID,
		ArticleUser: map[domain.ArticleID][]ports.AuthorizationRule{articleID: rules},
		RoleGlobal:  map[domain.RoleID][]ports.AuthorizationRule{},
		ArticleRole: map[domain.ArticleID]map[domain.RoleID][]ports.AuthorizationRule{},
		TypeUser:    map[domain.ArticleTypeID][]ports.AuthorizationRule{},
		TypeRole:    map[domain.ArticleTypeID]map[domain.RoleID][]ports.AuthorizationRule{},
		LevelUser:   map[domain.ArticleLevelID][]ports.AuthorizationRule{},
		LevelRole:   map[domain.ArticleLevelID]map[domain.RoleID][]ports.AuthorizationRule{},
	}, nil
}

type storage struct {
	exists              bool
	size                int64
	transactionActive   *bool
	existsInTransaction *bool
	deleteCalls         *int
	presignDownloadErr  error
	statErr             error
	deleteErr           error
}

func (value storage) PresignUpload(context.Context, string, string, time.Duration, bool) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (value storage) PresignDownload(context.Context, string, time.Duration, bool, string) (string, time.Time, error) {
	if value.presignDownloadErr != nil {
		return "", time.Time{}, value.presignDownloadErr
	}
	return "https://download", time.Now(), nil
}

func (value storage) Exists(context.Context, string) (bool, error) {
	if value.transactionActive != nil && value.existsInTransaction != nil && *value.transactionActive {
		*value.existsInTransaction = true
	}
	return value.exists, nil
}

func (value storage) Stat(context.Context, string) (sharedstorage.ObjectInfo, bool, error) {
	if value.statErr != nil {
		return sharedstorage.ObjectInfo{}, false, value.statErr
	}
	if value.transactionActive != nil && value.existsInTransaction != nil && *value.transactionActive {
		*value.existsInTransaction = true
	}
	size := value.size
	if value.exists && size == 0 {
		size = 10
	}
	return sharedstorage.ObjectInfo{Size: size, ContentType: "image/png"}, value.exists, nil
}

func (value storage) Get(context.Context, string, int64) (sharedstorage.Object, error) {
	return sharedstorage.Object{}, nil
}

func (value storage) Delete(context.Context, string) error {
	if value.deleteCalls != nil {
		*value.deleteCalls++
	}
	return value.deleteErr
}

type auditAppender struct{ events []ports.AuditEvent }

func (appender *auditAppender) Append(_ context.Context, event ports.AuditEvent) error {
	appender.events = append(appender.events, event)
	return nil
}

type transactionManager struct{ active *bool }

func (manager transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	if manager.active != nil {
		*manager.active = true
		defer func() { *manager.active = false }()
	}
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

func TestExecuteRequiresExistingObjectBeforeAvailable(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	audit := &auditAppender{}
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: false},
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, ports.ErrArticleFileNotReady) || files.updates != 0 || len(audit.events) != 0 {
		t.Fatalf("error=%v updates=%d events=%d", err, files.updates, len(audit.events))
	}
}

func TestExecuteMarksAvailableAndAuditsOnce(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	audit := &auditAppender{}
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 42},
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)
	command := Command{
		ActorID:   article.CreatedBy().UUID(),
		ArticleID: article.ID().UUID(),
		FileID:    file.ID().UUID(),
		Status:    enums.ArticleFileStatusAvailable,
	}

	result, err := useCase.Execute(context.Background(), command)
	if err != nil {
		t.Fatal(err)
	}
	if result.File.Status() != enums.ArticleFileStatusAvailable || result.File.SizeBytes() != 42 ||
		files.updates != 1 ||
		len(audit.events) != 1 ||
		result.DownloadURL == "" {
		t.Fatalf("result=%#v updates=%d events=%#v", result, files.updates, audit.events)
	}
	if _, err = useCase.Execute(context.Background(), command); err != nil {
		t.Fatal(err)
	}
	if files.updates != 1 || len(audit.events) != 1 {
		t.Fatalf("idempotence updates=%d events=%d", files.updates, len(audit.events))
	}
}

func TestExecuteRejectsAndDeletesOversizedObject(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	deleteCalls := 0
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 101, deleteCalls: &deleteCalls},
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, filecommon.ErrInvalidFileSize) || files.file.Status() != enums.ArticleFileStatusError ||
		deleteCalls != 1 {
		t.Fatalf("error=%v status=%s deleteCalls=%d", err, files.file.Status(), deleteCalls)
	}
}

func TestExecuteChecksStorageBeforeOpeningTransaction(t *testing.T) {
	article, articleType, file := fixture(t)
	active, existsInTransaction := false, false
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		&fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, transactionActive: &active, existsInTransaction: &existsInTransaction},
		&auditAppender{},
		transactionManager{active: &active},
		fixedClock{now: time.Now()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if existsInTransaction {
		t.Fatal("storage Exists was called inside the database transaction")
	}
}

func TestExecuteHidesArticleWithoutView(t *testing.T) {
	article, articleType, file := fixture(t)
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		&fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{}),
		storage{},
		&auditAppender{},
		transactionManager{},
		fixedClock{},
	)
	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, ports.ErrArticleNotFound) {
		t.Fatalf("error=%v", err)
	}
}

func TestExecuteRequiresEditAfterView(t *testing.T) {
	article, articleType, file := fixture(t)
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		&fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(permissionReader{allowed: map[string]bool{permissions.ArticleView: true}}),
		storage{},
		&auditAppender{},
		transactionManager{},
		fixedClock{},
	)
	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, authorize.ErrForbidden) {
		t.Fatalf("error=%v", err)
	}
}

func TestExecuteHidesArchivedArticle(t *testing.T) {
	article, articleType, file := fixture(t)
	archivedAt := time.Now()
	article = domain.RehydrateArticle(
		article.ID(),
		article.Slug(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
		article.SectionID(),
		article.CreatedBy(),
		article.OwnerID(),
		article.PublishedVersionID(),
		article.DraftVersionID(),
		article.SortOrder(),
		article.CreatedAt(),
		article.UpdatedAt(),
		&archivedAt,
		nil,
	)
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		&fileStore{file: file},
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true},
		&auditAppender{},
		transactionManager{},
		fixedClock{},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, ports.ErrArticleNotFound) {
		t.Fatalf("error=%v", err)
	}
}

func TestExecuteUsesPersistedClassificationForSizeLimit(t *testing.T) {
	article, articleType, attachment := fixture(t)
	files := &fileStore{file: attachment}
	audit := &auditAppender{}
	useCase := New(
		time.Minute,
		100,
		200,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 150},
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)
	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    attachment.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if err != nil {
		t.Fatalf("attachment within its own limit was rejected: %v", err)
	}

	inline := domain.NewArticleFile(
		attachment.ID(),
		attachment.ArticleID(),
		attachment.OriginalName(),
		attachment.StoragePath(),
		attachment.MimeType(),
		10,
		attachment.StorageProvider(),
		attachment.UploadedBy(),
		true,
		time.Now(),
	)
	files = &fileStore{file: inline}
	useCase = New(
		time.Minute,
		100,
		200,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 150},
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)
	_, err = useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    inline.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, filecommon.ErrInvalidFileSize) {
		t.Fatalf("inline image over its limit error = %v", err)
	}
}

func fixture(t *testing.T) (domain.Article, domain.ArticleType, domain.ArticleFile) {
	t.Helper()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	typeID, _ := domain.NewArticleTypeID(uuid.NewV7())
	levelID, _ := domain.NewArticleLevelID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	slug, _ := domain.NewSlug("article-file")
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
	return article, articleType, file
}

func TestExecuteMapsDownloadSigningFailureToUnavailable(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	audit := &auditAppender{}
	cause := errors.New("s3 down")
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 42, presignDownloadErr: cause},
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, filecommon.ErrStorageUnavailable) || !errors.Is(err, cause) {
		t.Fatalf("error = %v, want the typed unavailable error", err)
	}
	// The confirmation was already committed; a later retry must not repeat it.
	if files.updates != 1 || len(audit.events) != 1 {
		t.Fatalf("updates=%d events=%d", files.updates, len(audit.events))
	}
}

func TestExecutePreservesCancellationDuringDownloadSigning(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage{exists: true, size: 42, presignDownloadErr: context.Canceled},
		&auditAppender{},
		transactionManager{},
		fixedClock{now: time.Now()},
	)

	_, err := useCase.Execute(
		context.Background(),
		Command{
			ActorID:   article.CreatedBy().UUID(),
			ArticleID: article.ID().UUID(),
			FileID:    file.ID().UUID(),
			Status:    enums.ArticleFileStatusAvailable,
		},
	)
	if !errors.Is(err, context.Canceled) || errors.Is(err, filecommon.ErrStorageUnavailable) {
		t.Fatalf("error = %v, want the cancellation preserved", err)
	}
}

type failOnceDownloadStorage struct {
	storage
	presignCalls int
	presignErr   error
}

func (value *failOnceDownloadStorage) PresignDownload(context.Context, string, time.Duration, bool, string) (string, time.Time, error) {
	value.presignCalls++
	if value.presignCalls == 1 && value.presignErr != nil {
		return "", time.Time{}, value.presignErr
	}
	return "https://download", time.Now(), nil
}

func TestExecuteRetryAfterDownloadSigningFailureReusesConfirmedFile(t *testing.T) {
	article, articleType, file := fixture(t)
	files := &fileStore{file: file}
	audit := &auditAppender{}
	storage := &failOnceDownloadStorage{
		storage:    storage{exists: true, size: 42},
		presignErr: errors.New("s3 down"),
	}
	useCase := New(
		time.Minute,
		100,
		100,
		articleStore{article: article},
		files,
		catalogStore{articleType: articleType},
		authorize.NewChecker(
			permissionReader{allowed: map[string]bool{permissions.ArticleView: true, permissions.ArticleEdit: true}},
		),
		storage,
		audit,
		transactionManager{},
		fixedClock{now: time.Now()},
	)
	command := Command{
		ActorID:   article.CreatedBy().UUID(),
		ArticleID: article.ID().UUID(),
		FileID:    file.ID().UUID(),
		Status:    enums.ArticleFileStatusAvailable,
	}

	if _, err := useCase.Execute(context.Background(), command); !errors.Is(err, filecommon.ErrStorageUnavailable) {
		t.Fatalf("first confirmation error = %v, want ErrStorageUnavailable", err)
	}
	result, err := useCase.Execute(context.Background(), command)
	if err != nil {
		t.Fatalf("retry error = %v, want nil", err)
	}
	if result.DownloadURL != "https://download" {
		t.Fatalf("download URL = %q, want the signed URL", result.DownloadURL)
	}
	if result.File.Status() != enums.ArticleFileStatusAvailable {
		t.Fatalf("file status = %v, want available", result.File.Status())
	}
	if files.updates != 1 || len(audit.events) != 1 || storage.presignCalls != 2 {
		t.Fatalf(
			"updates=%d events=%d presignCalls=%d, want 1/1/2",
			files.updates,
			len(audit.events),
			storage.presignCalls,
		)
	}
}
