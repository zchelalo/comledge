package purgefile

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
)

type fileStore struct {
	ports.FileStore
	candidates      []domain.StorageDeletionCandidate
	claimed         map[string]bool
	claimDeadline   time.Time
	claimStartedAt  time.Time
	completed       []domain.ArticleFileID
	completedAt     time.Time
	deferred        map[string]time.Time
	deferredAt      time.Time
	failClaim       error
	completeMissing bool
}

func (store *fileStore) ListStorageDeletionCandidates(
	context.Context,
	time.Time,
	int32,
) ([]domain.StorageDeletionCandidate, error) {
	return store.candidates, nil
}

func (store *fileStore) ClaimStorageDeletion(
	_ context.Context,
	candidate domain.StorageDeletionCandidate,
	claimedUntil, now time.Time,
) (bool, error) {
	if store.failClaim != nil {
		return false, store.failClaim
	}
	if store.claimed[candidate.ID.String()] {
		return false, nil
	}
	store.claimed[candidate.ID.String()] = true
	store.claimDeadline = claimedUntil
	store.claimStartedAt = now
	return true, nil
}

func (store *fileStore) CompleteStorageDeletion(
	_ context.Context,
	candidate domain.StorageDeletionCandidate,
	_, now time.Time,
) (bool, error) {
	if store.completeMissing {
		return false, nil
	}
	store.completed = append(store.completed, candidate.ID)
	store.completedAt = now
	return true, nil
}

func (store *fileStore) DeferStorageDeletion(
	_ context.Context,
	candidate domain.StorageDeletionCandidate,
	_, retryAt, now time.Time,
) (bool, error) {
	store.deferred[candidate.ID.String()] = retryAt
	store.deferredAt = now
	return true, nil
}

type storage struct {
	failPaths map[string]bool
	deletes   []string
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

func (value *storage) Delete(_ context.Context, path string) error {
	value.deletes = append(value.deletes, path)
	if value.failPaths[path] {
		return errors.New("storage unavailable")
	}
	return nil
}

type fixedClock struct{ now time.Time }

func (value fixedClock) Now() time.Time { return value.now }

// advancingClock moves forward on every read so a test can prove the worker
// re-reads the time per candidate instead of freezing the batch start.
type advancingClock struct {
	now  time.Time
	step time.Duration
}

func (value *advancingClock) Now() time.Time {
	current := value.now
	value.now = value.now.Add(value.step)
	return current
}

func newCandidate(t *testing.T, path string, due time.Time) domain.StorageDeletionCandidate {
	t.Helper()
	id, err := domain.NewArticleFileID(uuid.NewV7())
	if err != nil {
		t.Fatal(err)
	}
	return domain.StorageDeletionCandidate{ID: id, StoragePath: path, DeleteAfter: due}
}

func TestExecuteRemovesDueObjects(t *testing.T) {
	now := time.Now().UTC()
	candidate := newCandidate(t, "articles/a.png", now.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{candidate},
		claimed:    map[string]bool{},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{}}
	useCase := New(10, files, objects, fixedClock{now: now})

	processed, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if processed != 1 || len(files.completed) != 1 {
		t.Fatalf("processed=%d completed=%d", processed, len(files.completed))
	}
	if len(objects.deletes) != 1 || objects.deletes[0] != candidate.StoragePath {
		t.Fatalf("deletes=%v", objects.deletes)
	}
	if _, deferred := files.deferred[candidate.ID.String()]; deferred {
		t.Fatal("a successful deletion must not be deferred")
	}
}

func TestExecuteDefersFailedObjectWithoutStoppingTheBatch(t *testing.T) {
	now := time.Now().UTC()
	failing := newCandidate(t, "articles/broken.png", now.Add(-time.Minute))
	healthy := newCandidate(t, "articles/ok.png", now.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{failing, healthy},
		claimed:    map[string]bool{},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{failing.StoragePath: true}}
	useCase := New(10, files, objects, fixedClock{now: now})

	processed, err := useCase.Execute(context.Background())
	if err == nil {
		t.Fatal("expected the failing deletion to be reported")
	}
	if processed != 1 || len(files.completed) != 1 || files.completed[0] != healthy.ID {
		t.Fatalf("processed=%d completed=%v", processed, files.completed)
	}
	retryAt, deferred := files.deferred[failing.ID.String()]
	if !deferred {
		t.Fatal("the failing object must be deferred")
	}
	if !retryAt.Equal(now.Add(retryCooldown)) {
		t.Fatalf("retry_at=%v", retryAt)
	}
}

func TestExecuteSkipsCandidatesClaimedByAnotherWorker(t *testing.T) {
	now := time.Now().UTC()
	candidate := newCandidate(t, "articles/a.png", now.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{candidate},
		claimed:    map[string]bool{candidate.ID.String(): true},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{}}
	useCase := New(10, files, objects, fixedClock{now: now})

	processed, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if processed != 0 || len(objects.deletes) != 0 || len(files.completed) != 0 {
		t.Fatalf("processed=%d deletes=%v completed=%v", processed, objects.deletes, files.completed)
	}
}

func TestExecuteStopsOnCancelledContext(t *testing.T) {
	now := time.Now().UTC()
	candidate := newCandidate(t, "articles/a.png", now.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{candidate},
		claimed:    map[string]bool{},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{}}
	useCase := New(10, files, objects, fixedClock{now: now})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := useCase.Execute(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
	if len(objects.deletes) != 0 {
		t.Fatalf("deletes=%v", objects.deletes)
	}
}

func TestExecuteReadsTheClockPerCandidate(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	step := 20 * time.Minute
	candidate := newCandidate(t, "articles/slow.png", start.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{candidate},
		claimed:    map[string]bool{},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{candidate.StoragePath: true}}
	useCase := New(10, files, objects, &advancingClock{now: start, step: step})

	if _, err := useCase.Execute(context.Background()); err == nil {
		t.Fatal("expected the failing deletion to be reported")
	}

	// The first read lists the batch; the claim must use the following read, so
	// a slow batch never writes a deadline that has already passed.
	claimedAt := start.Add(step)
	if !files.claimStartedAt.Equal(claimedAt) {
		t.Fatalf("claim started at %v, want %v", files.claimStartedAt, claimedAt)
	}
	if !files.claimDeadline.Equal(claimedAt.Add(claimWindow)) {
		t.Fatalf("claim deadline %v", files.claimDeadline)
	}
	failedAt := claimedAt.Add(step)
	if !files.deferredAt.Equal(failedAt) {
		t.Fatalf("deferred at %v, want %v", files.deferredAt, failedAt)
	}
	if retryAt := files.deferred[candidate.ID.String()]; !retryAt.Equal(failedAt.Add(retryCooldown)) {
		t.Fatalf("retry at %v", retryAt)
	}
}

func TestExecuteRecordsCompletionAtItsOwnTime(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	step := 30 * time.Minute
	candidate := newCandidate(t, "articles/a.png", start.Add(-time.Minute))
	files := &fileStore{
		candidates: []domain.StorageDeletionCandidate{candidate},
		claimed:    map[string]bool{},
		deferred:   map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{}}
	useCase := New(10, files, objects, &advancingClock{now: start, step: step})

	processed, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if processed != 1 {
		t.Fatalf("processed=%d", processed)
	}
	if !files.completedAt.Equal(start.Add(2 * step)) {
		t.Fatalf("completed at %v, want %v", files.completedAt, start.Add(2*step))
	}
}

func TestExecuteDoesNotCountASupersededCompletion(t *testing.T) {
	now := time.Now().UTC()
	candidate := newCandidate(t, "articles/a.png", now.Add(-time.Minute))
	files := &fileStore{
		candidates:      []domain.StorageDeletionCandidate{candidate},
		claimed:         map[string]bool{},
		completeMissing: true,
		deferred:        map[string]time.Time{},
	}
	objects := &storage{failPaths: map[string]bool{}}
	useCase := New(10, files, objects, fixedClock{now: now})

	processed, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if processed != 0 || len(files.completed) != 0 {
		t.Fatalf("processed=%d completed=%v", processed, files.completed)
	}
}
