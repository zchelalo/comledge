package markabandoned

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

// cleanupRetryCooldown keeps a file whose object deletion keeps failing from
// occupying every batch and starving the other candidates.
const cleanupRetryCooldown = 15 * time.Minute

type UseCase struct {
	ttl          time.Duration
	inlineTTL    time.Duration
	batchSize    int32
	articles     ports.ArticleStore
	files        ports.FileStore
	references   ports.VersionReferenceStore
	storage      sharedstorage.Storage
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	ttl time.Duration,
	inlineTTL time.Duration,
	batchSize int,
	articles ports.ArticleStore,
	files ports.FileStore,
	references ports.VersionReferenceStore,
	storage sharedstorage.Storage,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		ttl:          ttl,
		inlineTTL:    inlineTTL,
		batchSize:    int32(batchSize),
		articles:     articles,
		files:        files,
		references:   references,
		storage:      storage,
		transactions: transactions,
		clock:        clock,
	}
}

// Execute runs both cleanup passes. A failure in one pass or one file never
// prevents the remaining work from running, and the returned count only
// includes files whose object was actually removed.
func (useCase *UseCase) Execute(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	now := useCase.clock.Now().UTC()
	uploadsProcessed, uploadsErr := useCase.cleanAbandonedUploads(ctx, now)
	if err := ctx.Err(); err != nil {
		return uploadsProcessed, errors.Join(uploadsErr, err)
	}
	inlineProcessed, inlineErr := useCase.cleanInlineImages(ctx, now)
	return uploadsProcessed + inlineProcessed, errors.Join(uploadsErr, inlineErr)
}

// cleanAbandonedUploads removes uploads that never reached confirmation. Rows
// are first moved to a recoverable error state and only then has their object
// deleted, so a storage failure can be retried on a later run.
func (useCase *UseCase) cleanAbandonedUploads(ctx context.Context, now time.Time) (int, error) {
	files, err := useCase.files.ListStaleForCleanup(
		ctx,
		now.Add(-useCase.ttl),
		now.Add(-cleanupRetryCooldown),
		useCase.batchSize,
	)
	if err != nil {
		return 0, err
	}
	processed := 0
	var failures []error
	for _, candidate := range files {
		if ctx.Err() != nil {
			break
		}
		completed, cleanupErr := useCase.processAbandonedUpload(ctx, candidate, now)
		if completed {
			processed++
		}
		if cleanupErr != nil {
			failures = append(failures, cleanupErr)
		}
	}
	return processed, errors.Join(failures...)
}

func (useCase *UseCase) processAbandonedUpload(
	ctx context.Context,
	candidate domain.ArticleFile,
	now time.Time,
) (bool, error) {
	storagePath := ""
	changed := false
	err := useCase.transactions.Within(ctx, func(ctx context.Context) error {
		file, err := useCase.files.ByIDForUpdate(ctx, candidate.ID())
		if err != nil {
			return err
		}
		if (file.Status() != enums.ArticleFileStatusUploading && file.Status() != enums.ArticleFileStatusError) ||
			!file.CreatedAt().Before(now.Add(-useCase.ttl)) {
			return nil
		}
		if file.Status() == enums.ArticleFileStatusUploading {
			file.MarkError(now)
			if err = useCase.files.Update(ctx, file); err != nil {
				return err
			}
		}
		storagePath = file.StoragePath()
		changed = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("mark abandoned upload %s: %w", candidate.ID().String(), err)
	}
	if !changed {
		return false, nil
	}
	if err = useCase.storage.Delete(ctx, storagePath); err != nil {
		retryErr := useCase.deferAbandonedRetry(ctx, candidate.ID(), now)
		return false, errors.Join(
			fmt.Errorf("delete abandoned upload %s: %w", candidate.ID().String(), err),
			retryErr,
		)
	}
	if err = useCase.finalizeDeletion(ctx, candidate.ID(), now); err != nil {
		return false, fmt.Errorf("finalize abandoned upload %s: %w", candidate.ID().String(), err)
	}
	return true, nil
}

// deferAbandonedRetry pushes the retry timestamp of an errored file forward so
// the next batch can make progress on other candidates.
func (useCase *UseCase) deferAbandonedRetry(
	ctx context.Context,
	id domain.ArticleFileID,
	now time.Time,
) error {
	return useCase.transactions.Within(ctx, func(ctx context.Context) error {
		file, err := useCase.files.ByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if !file.MarkCleanupRetried(now) {
			return nil
		}
		return useCase.files.Update(ctx, file)
	})
}

// cleanInlineImages removes confirmed images that were uploaded for insertion
// into content but never referenced by a retained version. The article is
// locked before the file so the reference check cannot race a concurrent edit,
// and referenced images, normal attachments, and recent uploads are preserved.
func (useCase *UseCase) cleanInlineImages(ctx context.Context, now time.Time) (int, error) {
	files, err := useCase.files.ListStaleInlineImagesForCleanup(
		ctx,
		now.Add(-useCase.inlineTTL),
		useCase.batchSize,
	)
	if err != nil {
		return 0, err
	}
	processed := 0
	var failures []error
	for _, candidate := range files {
		if ctx.Err() != nil {
			break
		}
		completed, cleanupErr := useCase.processInlineImage(ctx, candidate, now)
		if completed {
			processed++
		}
		if cleanupErr != nil {
			failures = append(failures, cleanupErr)
		}
	}
	return processed, errors.Join(failures...)
}

func (useCase *UseCase) processInlineImage(
	ctx context.Context,
	candidate domain.ArticleFile,
	now time.Time,
) (bool, error) {
	storagePath := ""
	changed := false
	err := useCase.transactions.Within(ctx, func(ctx context.Context) error {
		// A soft-deleted article cannot be edited, so its unreferenced inline
		// files are still cleaned instead of blocking the batch.
		if _, err := useCase.articles.ByIDForUpdate(ctx, candidate.ArticleID()); err != nil &&
			!errors.Is(err, ports.ErrArticleNotFound) {
			return err
		}
		file, err := useCase.files.ByIDForUpdate(ctx, candidate.ID())
		if err != nil {
			return err
		}
		uploadedAt := file.UploadedAt()
		if file.Status() != enums.ArticleFileStatusAvailable ||
			!file.InlineImage() ||
			uploadedAt == nil ||
			!uploadedAt.Before(now.Add(-useCase.inlineTTL)) ||
			file.DeletedAt() != nil {
			return nil
		}
		referenced, err := useCase.references.ReferencesFile(ctx, file.ArticleID(), file.ID())
		if err != nil {
			return err
		}
		if referenced {
			return nil
		}
		storagePath = file.StoragePath()
		if !file.MarkError(now) {
			return nil
		}
		changed = true
		return useCase.files.Update(ctx, file)
	})
	if err != nil {
		return false, fmt.Errorf("mark inline image %s: %w", candidate.ID().String(), err)
	}
	if !changed {
		return false, nil
	}
	if err = useCase.storage.Delete(ctx, storagePath); err != nil {
		return false, fmt.Errorf("delete inline image %s: %w", candidate.ID().String(), err)
	}
	if err = useCase.finalizeDeletion(ctx, candidate.ID(), now); err != nil {
		return false, fmt.Errorf("finalize inline image %s: %w", candidate.ID().String(), err)
	}
	return true, nil
}

func (useCase *UseCase) finalizeDeletion(
	ctx context.Context,
	id domain.ArticleFileID,
	now time.Time,
) error {
	return useCase.transactions.Within(ctx, func(ctx context.Context) error {
		file, err := useCase.files.ByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if file.Status() != enums.ArticleFileStatusError || file.DeletedAt() != nil {
			return nil
		}
		file.SoftDelete(now)
		return useCase.files.Update(ctx, file)
	})
}
