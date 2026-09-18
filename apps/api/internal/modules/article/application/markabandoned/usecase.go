package markabandoned

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

type UseCase struct {
	ttl          time.Duration
	batchSize    int32
	files        ports.FileStore
	storage      sharedstorage.Storage
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	ttl time.Duration,
	batchSize int,
	files ports.FileStore,
	storage sharedstorage.Storage,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		ttl:          ttl,
		batchSize:    int32(batchSize),
		files:        files,
		storage:      storage,
		transactions: transactions,
		clock:        clock,
	}
}

func (useCase *UseCase) Execute(ctx context.Context) (int, error) {
	now := useCase.clock.Now().UTC()
	files, err := useCase.files.ListStaleForCleanup(ctx, now.Add(-useCase.ttl), useCase.batchSize)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, candidate := range files {
		storagePath := ""
		changed := false
		err = useCase.transactions.Within(ctx, func(ctx context.Context) error {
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
			return processed, err
		}
		if !changed {
			continue
		}
		processed++
		if err = useCase.storage.Delete(ctx, storagePath); err != nil {
			return processed, err
		}
		err = useCase.transactions.Within(ctx, func(ctx context.Context) error {
			file, err := useCase.files.ByIDForUpdate(ctx, candidate.ID())
			if err != nil {
				return err
			}
			if file.Status() != enums.ArticleFileStatusError || file.DeletedAt() != nil {
				return nil
			}
			file.SoftDelete(now)
			return useCase.files.Update(ctx, file)
		})
		if err != nil {
			return processed, err
		}
	}
	return processed, nil
}
