package bootstrap

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

var k = koanf.New(".")

var (
	config     Config
	onceConfig sync.Once
	loadErr    error
)

type Config struct {
	Environment string
	ServiceName string
	Port        int

	DBHost string
	DBUser string
	DBPass string
	DBName string
	DBPort int

	DBSSLMode     string
	DBSSLRootCert string

	PaginatorLimitDefault int

	AllowedOrigins string

	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	JWTAccessPrivateKeyPath  string
	JWTAccessPublicKeyPath   string
	JWTRefreshPrivateKeyPath string
	JWTRefreshPublicKeyPath  string

	StorageProvider          string
	StorageBucket            string
	StorageRegion            string
	StorageEndpoint          string
	StoragePublicEndpoint    string
	StorageAccessKeyID       string
	StorageSecretAccessKey   string
	StorageForcePathStyle    bool
	StorageUploadURLTTL      time.Duration
	StorageDownloadURLTTL    time.Duration
	StorageMaxUploadBytes    int64
	AttachmentMaxBytes       int64
	AbandonedUploadTTL       time.Duration
	InlineImageOrphanTTL     time.Duration
	AbandonedPollInterval    time.Duration
	AbandonedUploadBatchSize int
}

func LoadConfig(dotenvPath string) (Config, error) {
	onceConfig.Do(func() {
		loadErr = k.Load(confmap.Provider(map[string]any{
			"ENVIRONMENT":  "development",
			"SERVICE_NAME": "comledge-api",
			"PORT":         8000,

			"PAGINATOR_LIMIT_DEFAULT": 10,

			"ACCESS_TOKEN_TTL":  "15m",
			"REFRESH_TOKEN_TTL": "720h",

			"STORAGE_PROVIDER":               "s3",
			"STORAGE_REGION":                 "us-east-1",
			"STORAGE_FORCE_PATH_STYLE":       false,
			"STORAGE_UPLOAD_URL_TTL":         "15m",
			"STORAGE_DOWNLOAD_URL_TTL":       "15m",
			"STORAGE_MAX_UPLOAD_BYTES":       10485760,
			"ARTICLE_ATTACHMENT_MAX_BYTES":   26214400,
			"ABANDONED_UPLOAD_TTL":           "1h",
			"INLINE_IMAGE_ORPHAN_TTL":        "168h",
			"ABANDONED_UPLOAD_POLL_INTERVAL": "1m",
			"ABANDONED_UPLOAD_BATCH_SIZE":    100,
		}, "."), nil)
		if loadErr != nil {
			return
		}

		if dotenvPath != "" {
			if _, err := os.Stat(dotenvPath); err == nil {
				loadErr = k.Load(file.Provider(dotenvPath), dotenv.Parser())
				if loadErr != nil {
					loadErr = fmt.Errorf("error loading %s: %w", dotenvPath, loadErr)
					return
				}
			} else if !os.IsNotExist(err) {
				loadErr = fmt.Errorf("error checking %s: %w", dotenvPath, err)
				return
			}
		}

		loadErr = k.Load(env.Provider("", ".", nil), nil)
		if loadErr != nil {
			return
		}

		shouldExistKeys := []string{
			"DB_HOST",
			"DB_USER",
			"DB_PASS",
			"DB_NAME",
			"DB_PORT",
			"ALLOWED_ORIGINS",
			"JWT_ACCESS_PRIVATE_KEY_PATH",
			"JWT_ACCESS_PUBLIC_KEY_PATH",
			"JWT_REFRESH_PRIVATE_KEY_PATH",
			"JWT_REFRESH_PUBLIC_KEY_PATH",
			"STORAGE_BUCKET",
		}

		for _, key := range shouldExistKeys {
			if !k.Exists(key) {
				loadErr = fmt.Errorf("missing required config key: %s", key)
				return
			}
		}

		port := k.Int("PORT")
		if port <= 0 {
			loadErr = fmt.Errorf("PORT must be a valid number > 0")
			return
		}

		dbPort := k.Int("DB_PORT")
		if dbPort <= 0 {
			loadErr = fmt.Errorf("DB_PORT must be a valid number > 0")
			return
		}

		sslMode := k.String("DB_SSLMODE")
		switch sslMode {
		case "", "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		default:
			loadErr = fmt.Errorf(
				"DB_SSLMODE must be one of disable, allow, prefer, require, verify-ca, verify-full",
			)
			return
		}

		paginatorLimitDefault := k.Int("PAGINATOR_LIMIT_DEFAULT")
		if paginatorLimitDefault <= 0 {
			loadErr = fmt.Errorf("PAGINATOR_LIMIT_DEFAULT must be a valid number > 0")
			return
		}

		accessTTLStr := k.String("ACCESS_TOKEN_TTL")
		accessTTL, err := time.ParseDuration(accessTTLStr)
		if err != nil || accessTTL <= 0 {
			loadErr = fmt.Errorf("ACCESS_TOKEN_TTL must be a valid duration (e.g. 15m)")
			return
		}

		refreshTTLStr := k.String("REFRESH_TOKEN_TTL")
		refreshTTL, err := time.ParseDuration(refreshTTLStr)
		if err != nil || refreshTTL <= 0 {
			loadErr = fmt.Errorf("REFRESH_TOKEN_TTL must be a valid duration (e.g. 720h)")
			return
		}

		if accessTTL >= refreshTTL {
			loadErr = fmt.Errorf("ACCESS_TOKEN_TTL must be smaller than REFRESH_TOKEN_TTL")
			return
		}

		if accessTTL > time.Hour {
			loadErr = fmt.Errorf("ACCESS_TOKEN_TTL too large (recommended <= 1h)")
			return
		}

		if k.String("STORAGE_PROVIDER") != "s3" {
			loadErr = fmt.Errorf("STORAGE_PROVIDER must be s3")
			return
		}
		if k.String("STORAGE_REGION") == "" {
			loadErr = fmt.Errorf("STORAGE_REGION is required")
			return
		}
		storageUploadTTL, err := positiveDuration("STORAGE_UPLOAD_URL_TTL")
		if err != nil {
			loadErr = err
			return
		}
		storageDownloadTTL, err := positiveDuration("STORAGE_DOWNLOAD_URL_TTL")
		if err != nil {
			loadErr = err
			return
		}
		abandonedTTL, err := positiveDuration("ABANDONED_UPLOAD_TTL")
		if err != nil {
			loadErr = err
			return
		}
		inlineImageOrphanTTL, err := positiveDuration("INLINE_IMAGE_ORPHAN_TTL")
		if err != nil {
			loadErr = err
			return
		}
		abandonedPollInterval, err := positiveDuration("ABANDONED_UPLOAD_POLL_INTERVAL")
		if err != nil {
			loadErr = err
			return
		}
		if k.Int64("STORAGE_MAX_UPLOAD_BYTES") <= 0 ||
			k.Int64("ARTICLE_ATTACHMENT_MAX_BYTES") <= 0 ||
			k.Int("ABANDONED_UPLOAD_BATCH_SIZE") <= 0 {
			loadErr = fmt.Errorf("storage upload limits must be greater than zero")
			return
		}

		accessPrivateKeyPath := k.String("JWT_ACCESS_PRIVATE_KEY_PATH")
		if _, err := os.Stat(accessPrivateKeyPath); err != nil {
			loadErr = fmt.Errorf("JWT_ACCESS_PRIVATE_KEY_PATH invalid: %w", err)
			return
		}

		accessPublicKeyPath := k.String("JWT_ACCESS_PUBLIC_KEY_PATH")
		if _, err := os.Stat(accessPublicKeyPath); err != nil {
			loadErr = fmt.Errorf("JWT_ACCESS_PUBLIC_KEY_PATH invalid: %w", err)
			return
		}

		refreshPrivateKeyPath := k.String("JWT_REFRESH_PRIVATE_KEY_PATH")
		if _, err := os.Stat(refreshPrivateKeyPath); err != nil {
			loadErr = fmt.Errorf("JWT_REFRESH_PRIVATE_KEY_PATH invalid: %w", err)
			return
		}

		refreshPublicKeyPath := k.String("JWT_REFRESH_PUBLIC_KEY_PATH")
		if _, err := os.Stat(refreshPublicKeyPath); err != nil {
			loadErr = fmt.Errorf("JWT_REFRESH_PUBLIC_KEY_PATH invalid: %w", err)
			return
		}

		config = Config{
			Environment:              k.String("ENVIRONMENT"),
			ServiceName:              k.String("SERVICE_NAME"),
			Port:                     port,
			DBHost:                   k.String("DB_HOST"),
			DBUser:                   k.String("DB_USER"),
			DBPass:                   k.String("DB_PASS"),
			DBName:                   k.String("DB_NAME"),
			DBPort:                   dbPort,
			DBSSLMode:                sslMode,
			DBSSLRootCert:            k.String("DB_SSLROOTCERT"),
			PaginatorLimitDefault:    paginatorLimitDefault,
			AllowedOrigins:           k.String("ALLOWED_ORIGINS"),
			AccessTokenTTL:           accessTTL,
			RefreshTokenTTL:          refreshTTL,
			JWTAccessPrivateKeyPath:  accessPrivateKeyPath,
			JWTAccessPublicKeyPath:   accessPublicKeyPath,
			JWTRefreshPrivateKeyPath: refreshPrivateKeyPath,
			JWTRefreshPublicKeyPath:  refreshPublicKeyPath,
			StorageProvider:          k.String("STORAGE_PROVIDER"),
			StorageBucket:            k.String("STORAGE_BUCKET"),
			StorageRegion:            k.String("STORAGE_REGION"),
			StorageEndpoint:          k.String("STORAGE_ENDPOINT"),
			StoragePublicEndpoint:    k.String("STORAGE_PUBLIC_ENDPOINT"),
			StorageAccessKeyID:       k.String("STORAGE_ACCESS_KEY_ID"),
			StorageSecretAccessKey:   k.String("STORAGE_SECRET_ACCESS_KEY"),
			StorageForcePathStyle:    k.Bool("STORAGE_FORCE_PATH_STYLE"),
			StorageUploadURLTTL:      storageUploadTTL,
			StorageDownloadURLTTL:    storageDownloadTTL,
			StorageMaxUploadBytes:    k.Int64("STORAGE_MAX_UPLOAD_BYTES"),
			AttachmentMaxBytes:       k.Int64("ARTICLE_ATTACHMENT_MAX_BYTES"),
			AbandonedUploadTTL:       abandonedTTL,
			InlineImageOrphanTTL:     inlineImageOrphanTTL,
			AbandonedPollInterval:    abandonedPollInterval,
			AbandonedUploadBatchSize: k.Int("ABANDONED_UPLOAD_BATCH_SIZE"),
		}
	})
	return config, loadErr
}

func GetConfig() Config { return config }

func positiveDuration(key string) (time.Duration, error) {
	value, err := time.ParseDuration(k.String(key))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a valid positive duration", key)
	}
	return value, nil
}
