package markabandoned

import (
	"context"
	"errors"
	"fmt"
	"sort"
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
	stale  []domain.ArticleFile
	inline []domain.ArticleFile
}

func (store *fileStore) ListStaleForCleanup(
	_ context.Context,
	_ time.Time,
	retryBefore time.Time,
	limit int32,
) ([]domain.ArticleFile, error) {
	active := store.active(store.stale, retryBefore, true)
	sort.SliceStable(active, func(i, j int) bool {
		if active[i].UpdatedAt().Equal(active[j].UpdatedAt()) {
			return active[i].ID().String() < active[j].ID().String()
		}
		return active[i].UpdatedAt().Before(active[j].UpdatedAt())
	})
	if limit > 0 && int(limit) < len(active) {
		active = active[:limit]
	}
	return active, nil
}

func (store *fileStore) ListStaleInlineImagesForCleanup(
	context.Context,
	time.Time,
	int32,
) ([]domain.ArticleFile, error) {
	return store.active(store.inline, time.Time{}, false), nil
}

func (store *fileStore) active(
	files []domain.ArticleFile,
	retryBefore time.Time,
	honorCooldown bool,
) []domain.ArticleFile {
	result := make([]domain.ArticleFile, 0, len(files))
	for _, file := range files {
		if file.DeletedAt() != nil {
			continue
		}
		if honorCooldown &&
			file.Status() == enums.ArticleFileStatusError &&
			!file.UpdatedAt().Before(retryBefore) {
			continue
		}
		result = append(result, file)
	}
	return result
}

func (store *fileStore) ByIDForUpdate(
	_ context.Context,
	id domain.ArticleFileID,
) (domain.ArticleFile, error) {
	if file, ok := store.find(id); ok {
		return file, nil
	}
	return domain.ArticleFile{}, ports.ErrArticleFileNotFound
}

func (store *fileStore) Update(_ context.Context, file domain.ArticleFile) error {
	for index, existing := range store.stale {
		if existing.ID() == file.ID() {
			store.stale[index] = file
			return nil
		}
	}
	for index, existing := range store.inline {
		if existing.ID() == file.ID() {
			store.inline[index] = file
			return nil
		}
	}
	return ports.ErrArticleFileNotFound
}

func (store *fileStore) find(id domain.ArticleFileID) (domain.ArticleFile, bool) {
	for _, file := range store.stale {
		if file.ID() == id {
			return file, true
		}
	}
	for _, file := range store.inline {
		if file.ID() == id {
			return file, true
		}
	}
	return domain.ArticleFile{}, false
}

type articleStore struct {
	ports.ArticleStore
	err error
}

func (store articleStore) ByIDForUpdate(context.Context, domain.ArticleID) (domain.Article, error) {
	return domain.Article{}, store.err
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

type storage struct {
	failures  int
	failPaths map[string]bool
	deletes   int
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

func (storage *storage) Delete(_ context.Context, path string) error {
	storage.deletes++
	if storage.failPaths[path] {
		return errors.New("storage unavailable")
	}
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

func (clock *fixedClock) Now() time.Time { return clock.now }

func newAbandonedFile(created time.Time, storagePath string) domain.ArticleFile {
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	fileID, _ := domain.NewArticleFileID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	return domain.NewArticleFile(
		fileID,
		articleID,
		"file.pdf",
		storagePath,
		"application/pdf",
		10,
		"s3",
		userID,
		false,
		created,
	)
}

func newInlineFile(now time.Time, created time.Time) domain.ArticleFile {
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
		true,
		created,
	)
	file.MarkAvailable(created)
	return file
}

func TestExecuteRetriesErrorRowsUntilObjectIsDeleted(t *testing.T) {
	now := time.Now().UTC()
	file := newAbandonedFile(now.Add(-2*time.Hour), "articles/file.pdf")
	files := &fileStore{stale: []domain.ArticleFile{file}}
	objects := &storage{failures: 1}
	clock := &fixedClock{now: now}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		clock,
	)

	processed, err := useCase.Execute(context.Background())
	if err == nil || processed != 0 ||
		files.stale[0].Status() != enums.ArticleFileStatusError ||
		files.stale[0].DeletedAt() != nil {
		t.Fatalf(
			"first run: processed=%d error=%v status=%s deleted=%v",
			processed,
			err,
			files.stale[0].Status(),
			files.stale[0].DeletedAt(),
		)
	}
	if !files.stale[0].UpdatedAt().Equal(now) {
		t.Fatalf("first run: updated_at = %v, want %v", files.stale[0].UpdatedAt(), now)
	}

	clock.now = now.Add(16 * time.Minute)
	processed, err = useCase.Execute(context.Background())
	if err != nil || processed != 1 ||
		files.stale[0].Status() != enums.ArticleFileStatusDeleted ||
		files.stale[0].DeletedAt() == nil ||
		objects.deletes != 2 {
		t.Fatalf(
			"retry: processed=%d error=%v status=%s deleted=%v deletes=%d",
			processed,
			err,
			files.stale[0].Status(),
			files.stale[0].DeletedAt(),
			objects.deletes,
		)
	}
}

func TestExecuteContinuesAfterStorageFailureInSamePass(t *testing.T) {
	now := time.Now().UTC()
	failing := newAbandonedFile(now.Add(-2*time.Hour), "articles/failing.pdf")
	working := newAbandonedFile(now.Add(-2*time.Hour), "articles/working.pdf")
	files := &fileStore{stale: []domain.ArticleFile{failing, working}}
	objects := &storage{failPaths: map[string]bool{"articles/failing.pdf": true}}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err == nil || processed != 1 {
		t.Fatalf("processed=%d error=%v, want 1 with error", processed, err)
	}
	if files.stale[0].Status() != enums.ArticleFileStatusError ||
		!files.stale[0].UpdatedAt().Equal(now) {
		t.Fatalf("failing file was not deferred: %+v", files.stale[0])
	}
	if files.stale[1].Status() != enums.ArticleFileStatusDeleted {
		t.Fatalf("working file was not deleted: %s", files.stale[1].Status())
	}
}

func TestExecuteRunsInlinePassAfterUploadFailure(t *testing.T) {
	now := time.Now().UTC()
	failing := newAbandonedFile(now.Add(-2*time.Hour), "articles/failing.pdf")
	inline := newInlineFile(now, now.Add(-2*time.Hour))
	files := &fileStore{
		stale:  []domain.ArticleFile{failing},
		inline: []domain.ArticleFile{inline},
	}
	objects := &storage{failPaths: map[string]bool{"articles/failing.pdf": true}}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{referenced: false},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err == nil || processed != 1 {
		t.Fatalf("processed=%d error=%v, want 1 with error", processed, err)
	}
	if files.inline[0].Status() != enums.ArticleFileStatusDeleted {
		t.Fatalf("inline image was not cleaned: %s", files.inline[0].Status())
	}
}

func TestExecuteDefersFailedFileAndProgressesNextBatch(t *testing.T) {
	now := time.Now().UTC()
	first := newAbandonedFile(now.Add(-3*time.Hour), "articles/first.pdf")
	first.MarkError(now.Add(-2 * time.Hour))
	second := newAbandonedFile(now.Add(-2*time.Hour), "articles/second.pdf")
	second.MarkError(now.Add(-time.Hour))
	files := &fileStore{stale: []domain.ArticleFile{first, second}}
	objects := &storage{failPaths: map[string]bool{"articles/first.pdf": true}}
	useCase := New(
		time.Hour,
		time.Hour,
		1,
		articleStore{},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err == nil || processed != 0 ||
		files.stale[0].Status() != enums.ArticleFileStatusError {
		t.Fatalf("first batch: processed=%d error=%v status=%s", processed, err, files.stale[0].Status())
	}

	processed, err = useCase.Execute(context.Background())
	if err != nil || processed != 1 ||
		files.stale[1].Status() != enums.ArticleFileStatusDeleted {
		t.Fatalf(
			"second batch: processed=%d error=%v second=%s",
			processed,
			err,
			files.stale[1].Status(),
		)
	}
}

// A healthy candidate must still be reached when permanently failing uploads
// outnumber the batches processable during one cooldown window.
func TestExecuteDoesNotStarveHealthyFileBehindPermanentFailures(t *testing.T) {
	now := time.Now().UTC()
	failPaths := map[string]bool{}
	stale := make([]domain.ArticleFile, 0, 21)
	for index := range 20 {
		path := fmt.Sprintf("articles/failing-%02d.pdf", index)
		failPaths[path] = true
		file := newAbandonedFile(now.Add(-2*time.Hour), path)
		file.MarkError(now.Add(-30 * time.Minute))
		stale = append(stale, file)
	}
	healthy := newAbandonedFile(now.Add(-time.Hour), "articles/healthy.pdf")
	healthy.MarkError(now.Add(-20 * time.Minute))
	stale = append(stale, healthy)
	files := &fileStore{stale: stale}
	objects := &storage{failPaths: failPaths}
	clock := &fixedClock{now: now}
	useCase := New(
		time.Hour,
		time.Hour,
		1,
		articleStore{},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		clock,
	)

	for range 25 {
		_, _ = useCase.Execute(context.Background())
		if files.stale[len(files.stale)-1].Status() == enums.ArticleFileStatusDeleted {
			break
		}
		clock.now = clock.now.Add(time.Minute)
	}
	if files.stale[len(files.stale)-1].Status() != enums.ArticleFileStatusDeleted {
		t.Fatal("healthy file was starved by permanently failing uploads")
	}
	for index := range 20 {
		if files.stale[index].Status() != enums.ArticleFileStatusError {
			t.Fatalf("failing upload %d was lost: %s", index, files.stale[index].Status())
		}
	}
}

func TestExecuteRemovesUnreferencedInlineImage(t *testing.T) {
	now := time.Now().UTC()
	file := newInlineFile(now, now.Add(-2*time.Hour))
	files := &fileStore{inline: []domain.ArticleFile{file}}
	objects := &storage{}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{referenced: false},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err != nil || processed != 1 ||
		files.inline[0].Status() != enums.ArticleFileStatusDeleted ||
		files.inline[0].DeletedAt() == nil ||
		objects.deletes != 1 {
		t.Fatalf(
			"processed=%d error=%v status=%s deleted=%v deletes=%d",
			processed,
			err,
			files.inline[0].Status(),
			files.inline[0].DeletedAt(),
			objects.deletes,
		)
	}
}

func TestExecuteCleansInlineImageOfDeletedArticle(t *testing.T) {
	now := time.Now().UTC()
	file := newInlineFile(now, now.Add(-2*time.Hour))
	files := &fileStore{inline: []domain.ArticleFile{file}}
	objects := &storage{}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{err: ports.ErrArticleNotFound},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err != nil || processed != 1 ||
		files.inline[0].Status() != enums.ArticleFileStatusDeleted ||
		objects.deletes != 1 {
		t.Fatalf(
			"processed=%d error=%v status=%s deletes=%d",
			processed,
			err,
			files.inline[0].Status(),
			objects.deletes,
		)
	}
}

func TestExecuteKeepsRecentlyConfirmedInlineImage(t *testing.T) {
	now := time.Now().UTC()
	file := newInlineFile(now, now.Add(-2*time.Hour))
	files := &fileStore{inline: []domain.ArticleFile{file}}
	objects := &storage{}
	useCase := New(
		time.Hour,
		168*time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{referenced: false},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err != nil || processed != 0 ||
		files.inline[0].Status() != enums.ArticleFileStatusAvailable ||
		files.inline[0].DeletedAt() != nil ||
		objects.deletes != 0 {
		t.Fatalf(
			"processed=%d error=%v status=%s deleted=%v deletes=%d",
			processed,
			err,
			files.inline[0].Status(),
			files.inline[0].DeletedAt(),
			objects.deletes,
		)
	}
}

func TestExecuteKeepsReferencedInlineImage(t *testing.T) {
	now := time.Now().UTC()
	file := newInlineFile(now, now.Add(-2*time.Hour))
	files := &fileStore{inline: []domain.ArticleFile{file}}
	objects := &storage{}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{referenced: true},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)

	processed, err := useCase.Execute(context.Background())
	if err != nil || processed != 0 ||
		files.inline[0].Status() != enums.ArticleFileStatusAvailable ||
		files.inline[0].DeletedAt() != nil ||
		objects.deletes != 0 {
		t.Fatalf(
			"processed=%d error=%v status=%s deleted=%v deletes=%d",
			processed,
			err,
			files.inline[0].Status(),
			files.inline[0].DeletedAt(),
			objects.deletes,
		)
	}
}

func TestExecuteStopsOnCanceledContext(t *testing.T) {
	now := time.Now().UTC()
	file := newAbandonedFile(now.Add(-2*time.Hour), "articles/file.pdf")
	files := &fileStore{stale: []domain.ArticleFile{file}}
	objects := &storage{}
	useCase := New(
		time.Hour,
		time.Hour,
		100,
		articleStore{},
		files,
		referenceStore{},
		objects,
		transactionManager{},
		&fixedClock{now: now},
	)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	processed, err := useCase.Execute(ctx)
	if !errors.Is(err, context.Canceled) || processed != 0 || objects.deletes != 0 {
		t.Fatalf("processed=%d error=%v deletes=%d", processed, err, objects.deletes)
	}
}
