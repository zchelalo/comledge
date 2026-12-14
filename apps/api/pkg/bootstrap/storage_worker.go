package bootstrap

import (
	"context"
	"errors"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/markabandoned"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/purgefile"
	"go.uber.org/zap"
)

// runStorageCleanup runs both storage maintenance passes on every tick. It stops
// only when the worker context is cancelled, and does not report that
// cancellation as a failure: Cleanup waits for it before closing the database.
func runStorageCleanup(
	ctx context.Context,
	log *zap.Logger,
	interval time.Duration,
	abandoned *markabandoned.UseCase,
	purge *purgefile.UseCase,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cleanAbandonedUploads(ctx, log, abandoned)
			cleanStorageDeletions(ctx, log, purge)
		}
	}
}

func cleanAbandonedUploads(ctx context.Context, log *zap.Logger, useCase *markabandoned.UseCase) {
	processed, err := useCase.Execute(ctx)
	if processed > 0 {
		log.Info("cleaned abandoned uploads", zap.Int("processed", processed))
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Error(
			"failed to clean abandoned uploads",
			zap.String("stage", "clean_abandoned_uploads"),
			zap.Int("processed", processed),
			zap.Error(err),
		)
	}
}

func cleanStorageDeletions(ctx context.Context, log *zap.Logger, useCase *purgefile.UseCase) {
	processed, err := useCase.Execute(ctx)
	if processed > 0 {
		log.Info("removed deleted article file objects", zap.Int("processed", processed))
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Error(
			"failed to remove deleted article file objects",
			zap.String("stage", "purge_article_file_objects"),
			zap.Int("processed", processed),
			zap.Error(err),
		)
	}
}
