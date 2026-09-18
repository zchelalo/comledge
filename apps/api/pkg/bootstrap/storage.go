package bootstrap

import (
	"context"
	"fmt"

	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	s3storage "github.com/zchelalo/comledge/apps/api/internal/shared/storage/s3"
)

func newStorage(ctx context.Context, cfg Config) (sharedstorage.Storage, error) {
	switch cfg.StorageProvider {
	case "s3":
		return s3storage.New(ctx, s3storage.Config{
			Bucket:          cfg.StorageBucket,
			Region:          cfg.StorageRegion,
			Endpoint:        cfg.StorageEndpoint,
			PublicEndpoint:  cfg.StoragePublicEndpoint,
			AccessKeyID:     cfg.StorageAccessKeyID,
			SecretAccessKey: cfg.StorageSecretAccessKey,
			ForcePathStyle:  cfg.StorageForcePathStyle,
		})
	default:
		return nil, fmt.Errorf("unsupported storage provider %q", cfg.StorageProvider)
	}
}
