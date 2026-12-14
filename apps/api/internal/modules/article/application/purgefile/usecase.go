// Package purgefile removes the storage object of article files that were
// soft-deleted. The database mutation and its audit event already committed when
// the deletion was requested, so this worker completes the external side effect
// with retries instead of failing the request that asked for it.
package purgefile

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
)

const (
	// retryCooldown sends a file whose object deletion just failed to the back of
	// the queue so one failing object cannot starve the rest.
	retryCooldown = 15 * time.Minute
	// claimWindow bounds an attempt. A worker that dies mid-attempt releases the
	// row through this deadline instead of losing the pending deletion.
	claimWindow = 10 * time.Minute
	// objectTimeout bounds a single object deletion so one slow object does not
	// consume the whole batch.
	objectTimeout = 30 * time.Second
)

type UseCase struct {
	batchSize int32
	files     ports.FileStore
	storage   sharedstorage.Storage
	clock     clock.Clock
}

func New(
	batchSize int,
	files ports.FileStore,
	storage sharedstorage.Storage,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		batchSize: int32(batchSize),
		files:     files,
		storage:   storage,
		clock:     clock,
	}
}

// Execute removes the objects due for deletion. A failure in one file never
// prevents the remaining work, and the returned count only includes files whose
// object was actually removed.
func (useCase *UseCase) Execute(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := useCase.clock.Now().UTC()
	candidates, err := useCase.files.ListStorageDeletionCandidates(ctx, now, useCase.batchSize)
	if err != nil {
		return 0, fmt.Errorf("list article file storage deletions: %w", err)
	}

	processed := 0
	var failures []error
	for _, candidate := range candidates {
		if ctx.Err() != nil {
			break
		}
		completed, purgeErr := useCase.process(ctx, candidate)
		if completed {
			processed++
		}
		if purgeErr != nil {
			failures = append(failures, purgeErr)
		}
	}
	return processed, errors.Join(failures...)
}

func (useCase *UseCase) process(
	ctx context.Context,
	candidate domain.StorageDeletionCandidate,
) (bool, error) {
	// Read the clock per candidate: a slow batch must not write claim or retry
	// deadlines that are already in the past.
	claimedAt := useCase.clock.Now().UTC()
	claimedUntil := claimedAt.Add(claimWindow)
	claimed, err := useCase.files.ClaimStorageDeletion(ctx, candidate, claimedUntil, claimedAt)
	if err != nil {
		return false, fmt.Errorf("claim article file storage deletion %s: %w", candidate.ID.String(), err)
	}
	if !claimed {
		// Another worker claimed it or the row is no longer pending.
		return false, nil
	}

	if err = useCase.deleteObject(ctx, candidate.StoragePath); err != nil {
		retryErr := useCase.deferRetry(ctx, candidate, claimedUntil)
		return false, errors.Join(
			fmt.Errorf("delete article file object %s: %w", candidate.ID.String(), err),
			retryErr,
		)
	}
	completedAt := useCase.clock.Now().UTC()
	updated, err := useCase.files.CompleteStorageDeletion(
		ctx,
		candidate,
		claimedUntil,
		completedAt,
	)
	if err != nil {
		// The object is gone. The next attempt re-runs the deletion, which is
		// idempotent, and completes the row instead of leaking the pending state.
		return false, fmt.Errorf("complete article file storage deletion %s: %w", candidate.ID.String(), err)
	}
	if !updated {
		// Another worker's claim superseded this one; it owns the completion.
		return false, nil
	}
	return true, nil
}

func (useCase *UseCase) deleteObject(ctx context.Context, storagePath string) error {
	objectCtx, cancel := context.WithTimeout(ctx, objectTimeout)
	defer cancel()
	return useCase.storage.Delete(objectCtx, storagePath)
}

// deferRetry pushes the next attempt forward so the next batch makes progress on
// other candidates.
func (useCase *UseCase) deferRetry(
	ctx context.Context,
	candidate domain.StorageDeletionCandidate,
	claimedUntil time.Time,
) error {
	failedAt := useCase.clock.Now().UTC()
	retryAt := failedAt.Add(retryCooldown)
	if _, err := useCase.files.DeferStorageDeletion(
		ctx,
		candidate,
		claimedUntil,
		retryAt,
		failedAt,
	); err != nil {
		return fmt.Errorf("defer article file storage deletion %s: %w", candidate.ID.String(), err)
	}
	return nil
}
