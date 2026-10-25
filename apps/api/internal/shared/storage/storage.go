package storage

import (
	"context"
	"errors"
	"time"
)

var ErrObjectTooLarge = errors.New("storage object exceeds maximum size")

type ObjectInfo struct {
	Size        int64
	ContentType string
}

type Object struct {
	Data        []byte
	ContentType string
}

type Storage interface {
	PresignUpload(
		ctx context.Context,
		key, contentType string,
		expires time.Duration,
		useInternalEndpoint bool,
	) (string, time.Time, error)
	PresignDownload(
		ctx context.Context,
		key string,
		expires time.Duration,
		useInternalEndpoint bool,
		downloadName string,
	) (string, time.Time, error)
	Stat(ctx context.Context, key string) (ObjectInfo, bool, error)
	Exists(ctx context.Context, key string) (bool, error)
	Get(ctx context.Context, key string, maxBytes int64) (Object, error)
	Delete(ctx context.Context, key string) error
}
