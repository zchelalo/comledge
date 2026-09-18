package markabandoned

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type fileStore struct {
	ports.FileStore
	file domain.ArticleFile
}

func (store *fileStore) ListStaleForCleanup(context.Context, time.Time, int32) ([]domain.ArticleFile, error) {
	if store.file.DeletedAt() != nil {
		return nil, nil
	}
	return []domain.ArticleFile{store.file}, nil
}

func (store *fileStore) ByIDForUpdate(context.Context, domain.ArticleFileID) (domain.ArticleFile, error) {
	return store.file, nil
}

func (store *fileStore) Update(_ context.Context, file domain.ArticleFile) error {
	store.file = file
	return nil
}

type storage struct {
	failures int
	deletes  int
}

func (*storage) PresignUpload(context.Context, string, string, time.Duration, bool) (string, time.Time, error) {
	return "", time.Time{}, nil
}

func (*storage) PresignDownload(context.Context, string, time.Duration, bool) (string, time.Time, error) {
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
	storage.deletes++
	if storage.failures > 0 {
		storage.failures--
		return errors.New("storage unavailable")
	}
	return nil
}

type transactionManager struct{}

func (transactionManager) Within(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func TestExecuteRetriesErrorRowsUntilObjectIsDeleted(t *testing.T) {
	now := time.Now().UTC()
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	file := domain.NewArticleFile(
		fileID,
		articleID,
		"image.png",
		"articles/image.png",
		"image/png",
		10,
		"s3",
		userID,
		now.Add(-2*time.Hour),
	)
	files := &fileStore{file: file}
	objects := &storage{failures: 1}
	useCase := New(time.Hour, 100, files, objects, transactionManager{}, fixedClock{now: now})

	processed, err := useCase.Execute(context.Background())
	if err == nil || processed != 1 || files.file.Status() != enums.ArticleFileStatusError ||
		files.file.DeletedAt() != nil {
		t.Fatalf(
			"first run: processed=%d error=%v status=%s deleted=%v",
			processed,
			err,
			files.file.Status(),
			files.file.DeletedAt(),
		)
	}
	processed, err = useCase.Execute(context.Background())
	if err != nil || processed != 1 || files.file.Status() != enums.ArticleFileStatusDeleted ||
		files.file.DeletedAt() == nil ||
		objects.deletes != 2 {
		t.Fatalf(
			"retry: processed=%d error=%v status=%s deleted=%v deletes=%d",
			processed,
			err,
			files.file.Status(),
			files.file.DeletedAt(),
			objects.deletes,
		)
	}
}
