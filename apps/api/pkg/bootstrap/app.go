package bootstrap

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	authhttp "github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/tokens/jwt"
	"github.com/zchelalo/comledge/apps/api/internal/server"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"go.uber.org/zap"
)

type App struct {
	Server  *server.Server
	Cleanup func(context.Context) error
}

type dependencies struct {
	db           *pgxpool.Pool
	clock        clock.Clock
	ids          idgen.Generator
	transactions tx.Manager
	storage      sharedstorage.Storage
}

func InitApp(log *zap.Logger, cfg Config) (*App, error) {
	db, err := NewDB(context.Background(), cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	keys, err := jwt.LoadKeys(jwt.KeyPaths{
		AccessPrivatePath: cfg.JWTAccessPrivateKeyPath, AccessPublicPath: cfg.JWTAccessPublicKeyPath,
		RefreshPrivatePath: cfg.JWTRefreshPrivateKeyPath,
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("load jwt keys: %w", err)
	}
	storage, err := newStorage(context.Background(), cfg)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize storage: %w", err)
	}

	deps := dependencies{
		db:           db,
		clock:        clock.SystemClock{},
		ids:          idgen.UUIDGenerator{},
		transactions: tx.NewPostgresManager(db),
		storage:      storage,
	}
	authHandler, verifier := wireAuth(deps, keys, cfg)
	mdw := middleware.New(log, cfg.AllowedOrigins, verifier)

	userRouter, err := wireUser(context.Background(), deps, mdw, cfg)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("wire user module: %w", err)
	}
	articleRouter, abandonedUploads := wireArticle(deps, mdw, cfg)
	auditRouter := wireAudit(deps, mdw, cfg)
	authRouter := authhttp.NewRouter(authHandler, mdw)

	instance, err := server.New(
		fmt.Sprintf("0.0.0.0:%d", cfg.Port),
		mdw,
		authRouter.Register,
		userRouter.Register,
		articleRouter.Register,
		auditRouter.Register,
	)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create server: %w", err)
	}

	workerContext, cancelWorkers := context.WithCancel(context.Background())
	go runAbandonedUploadWorker(workerContext, log, cfg.AbandonedPollInterval, abandonedUploads)

	return &App{Server: instance, Cleanup: func(ctx context.Context) error {
		cancelWorkers()
		err := instance.Shutdown(ctx)
		db.Close()
		return err
	}}, nil
}
