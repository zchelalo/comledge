package s3storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
)

type Config struct {
	Bucket          string
	Region          string
	Endpoint        string
	PublicEndpoint  string
	AccessKeyID     string
	SecretAccessKey string
	ForcePathStyle  bool
}

type Storage struct {
	bucket            string
	client            *s3.Client
	publicPresigner   *s3.PresignClient
	internalPresigner *s3.PresignClient
}

func New(ctx context.Context, cfg Config) (*Storage, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("bucket is required")
	}
	if cfg.Region == "" {
		return nil, fmt.Errorf("region is required")
	}
	if cfg.Endpoint != "" && (cfg.AccessKeyID == "" || cfg.SecretAccessKey == "") {
		return nil, fmt.Errorf("access key and secret are required with a custom endpoint")
	}
	if (cfg.AccessKeyID == "") != (cfg.SecretAccessKey == "") {
		return nil, fmt.Errorf("access key and secret must be configured together")
	}

	loadOptions := []func(*config.LoadOptions) error{config.WithRegion(cfg.Region)}
	if cfg.AccessKeyID != "" || cfg.SecretAccessKey != "" {
		loadOptions = append(
			loadOptions,
			config.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(
					cfg.AccessKeyID,
					cfg.SecretAccessKey,
					"",
				),
			),
		)
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.UsePathStyle = cfg.ForcePathStyle
		if cfg.Endpoint != "" {
			options.BaseEndpoint = aws.String(cfg.Endpoint)
		}
	})
	publicClient := client
	if cfg.PublicEndpoint != "" {
		publicClient = s3.NewFromConfig(awsCfg, func(options *s3.Options) {
			options.UsePathStyle = cfg.ForcePathStyle
			options.BaseEndpoint = aws.String(cfg.PublicEndpoint)
		})
	}

	return &Storage{
		bucket:            cfg.Bucket,
		client:            client,
		publicPresigner:   s3.NewPresignClient(publicClient),
		internalPresigner: s3.NewPresignClient(client),
	}, nil
}

var _ sharedstorage.Storage = (*Storage)(nil)

// binaryContentType keeps attachment downloads unrenderable by the browser.
const binaryContentType = "application/octet-stream"

func (storage *Storage) PresignUpload(
	ctx context.Context,
	key, contentType string,
	expires time.Duration,
	useInternalEndpoint bool,
) (string, time.Time, error) {
	presigner := storage.publicPresigner
	if useInternalEndpoint {
		presigner = storage.internalPresigner
	}
	result, err := presigner.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(storage.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		func(options *s3.PresignOptions) {
			options.Expires = expires
		},
	)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%w: presign put object: %w", sharedstorage.ErrUnavailable, err)
	}
	return result.URL, time.Now().UTC().Add(expires), nil
}

func (storage *Storage) PresignDownload(
	ctx context.Context,
	key string,
	expires time.Duration,
	useInternalEndpoint bool,
	downloadName string,
) (string, time.Time, error) {
	presigner := storage.publicPresigner
	if useInternalEndpoint {
		presigner = storage.internalPresigner
	}
	input := downloadInput(
		storage.bucket,
		key,
		downloadName,
	)
	result, err := presigner.PresignGetObject(
		ctx,
		input,
		func(options *s3.PresignOptions) {
			options.Expires = expires
		},
	)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%w: presign get object: %w", sharedstorage.ErrUnavailable, err)
	}
	return result.URL, time.Now().UTC().Add(expires), nil
}

// downloadInput builds the signed GET request. Attachments keep their original
// name in a download disposition and a binary content type, so a browser never
// renders uploaded scripts, archives, or HTML as a trusted document. Inline
// images pass an empty name and keep their stored content type.
func downloadInput(bucket, key, downloadName string) *s3.GetObjectInput {
	input := &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key)}
	if downloadName == "" {
		return input
	}
	input.ResponseContentDisposition = aws.String(attachmentDisposition(downloadName))
	input.ResponseContentType = aws.String(binaryContentType)
	return input
}

// attachmentDisposition forces a download and keeps a quoted ASCII fallback
// alongside the UTF-8 name, because the signed query must remain header-safe.
func attachmentDisposition(name string) string {
	base := path.Base(strings.ReplaceAll(name, "\\", "/"))
	if base == "." || base == "/" || strings.TrimSpace(base) == "" {
		base = "download"
	}
	fallback := strings.Map(func(value rune) rune {
		if value < 32 || value > 126 || value == '"' || value == '\\' {
			return '_'
		}
		return value
	}, base)
	return fmt.Sprintf(
		"attachment; filename=\"%s\"; filename*=UTF-8''%s",
		fallback,
		url.PathEscape(base),
	)
}

func (storage *Storage) Exists(ctx context.Context, key string) (bool, error) {
	_, exists, err := storage.Stat(ctx, key)
	return exists, err
}

func (storage *Storage) Stat(ctx context.Context, key string) (sharedstorage.ObjectInfo, bool, error) {
	result, err := storage.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(storage.bucket),
		Key:    aws.String(key),
	})
	if err == nil {
		size := int64(-1)
		if result.ContentLength != nil {
			size = *result.ContentLength
		}
		return sharedstorage.ObjectInfo{
			Size:        size,
			ContentType: aws.ToString(result.ContentType),
		}, true, nil
	}
	if isNotFound(err) {
		return sharedstorage.ObjectInfo{}, false, nil
	}
	return sharedstorage.ObjectInfo{}, false, fmt.Errorf("%w: head object: %w", sharedstorage.ErrUnavailable, err)
}

func (storage *Storage) Get(ctx context.Context, key string, maxBytes int64) (sharedstorage.Object, error) {
	if maxBytes <= 0 {
		return sharedstorage.Object{}, fmt.Errorf("maximum object size must be greater than zero")
	}
	result, err := storage.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(storage.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isNotFound(err) {
			return sharedstorage.Object{}, sharedstorage.ErrObjectNotFound
		}
		return sharedstorage.Object{}, fmt.Errorf("%w: get object: %w", sharedstorage.ErrUnavailable, err)
	}
	defer result.Body.Close()
	if result.ContentLength != nil && *result.ContentLength > maxBytes {
		return sharedstorage.Object{}, sharedstorage.ErrObjectTooLarge
	}
	data, err := readAtMost(result.Body, maxBytes)
	if err != nil {
		return sharedstorage.Object{}, err
	}
	return sharedstorage.Object{Data: data, ContentType: aws.ToString(result.ContentType)}, nil
}

func readAtMost(reader io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: read object: %w", sharedstorage.ErrUnavailable, err)
	}
	if int64(len(data)) > maxBytes {
		return nil, sharedstorage.ErrObjectTooLarge
	}
	return data, nil
}

func (storage *Storage) Delete(ctx context.Context, key string) error {
	_, err := storage.client.DeleteObject(
		ctx,
		&s3.DeleteObjectInput{Bucket: aws.String(storage.bucket), Key: aws.String(key)},
	)
	if err != nil {
		return fmt.Errorf("%w: delete object: %w", sharedstorage.ErrUnavailable, err)
	}
	return nil
}

func isNotFound(err error) bool {
	var notFound *types.NotFound
	if errors.As(err, &notFound) {
		return true
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NotFound", "NoSuchKey", "404":
			return true
		}
	}
	return false
}
