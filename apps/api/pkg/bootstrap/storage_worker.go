package bootstrap

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/markabandoned"
	"go.uber.org/zap"
)

func runAbandonedUploadWorker(
	ctx context.Context,
	log *zap.Logger,
	interval time.Duration,
	useCase *markabandoned.UseCase,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processed, err := useCase.Execute(ctx)
			if processed > 0 {
				log.Info("cleaned abandoned uploads", zap.Int("processed", processed))
			}
			if err != nil {
				log.Error(
					"failed to clean abandoned uploads",
					zap.String("stage", "clean_abandoned_uploads"),
					zap.Int("processed", processed),
					zap.Error(err),
				)
			}
		}
	}
}
