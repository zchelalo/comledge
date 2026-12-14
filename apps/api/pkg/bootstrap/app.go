package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	authhttp "github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/http/v1"
	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/adapters/tokens/jwt"
	"github.com/zchelalo/comledge/apps/api/internal/server"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	sharedstorage "github.com/zchelalo/comledge/apps/api/internal/shared/storage"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"go.uber.org/zap"
)

// initTimeout bounds dependency initialization so an unreachable database or
// object store cannot block startup forever.
const initTimeout = 30 * time.Second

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
	initCtx, cancelInit := context.WithTimeout(context.Background(), initTimeout)
	defer cancelInit()

	db, err := NewDB(initCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	keys, err := jwt.LoadKeys(jwt.KeyPaths{
		AccessPrivatePath:  cfg.JWTAccessPrivateKeyPath,
		AccessPublicPath:   cfg.JWTAccessPublicKeyPath,
		RefreshPrivatePath: cfg.JWTRefreshPrivateKeyPath,
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("load jwt keys: %w", err)
	}
	storage, err := newStorage(initCtx, cfg)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize storage: %w", err)
	}

	deps := dependencies{
		db:           db,
		clock:        clock.SystemClock{},
		ids:          idgen.UUIDGenerator{},
		transactions: txpostgres.NewPostgresManager(db),
		storage:      storage,
	}
	authHandler, verifier := wireAuth(deps, keys, cfg)
	mdw := middleware.New(log, cfg.AllowedOrigins, tokenSubjectVerifier{verifier: verifier})

	userRouter, err := wireUser(initCtx, deps, mdw, cfg)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("wire user module: %w", err)
	}
	articleRouter, abandonedUploads, storagePurge := wireArticle(deps, mdw, cfg)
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

	// The worker context is independent from the initialization timeout: it must
	// live for the whole process and only stop through Cleanup.
	workerContext, cancelWorkers := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		runStorageCleanup(
			workerContext,
			log,
			cfg.AbandonedPollInterval,
			abandonedUploads,
			storagePurge,
		)
	}()

	return &App{Server: instance, Cleanup: func(ctx context.Context) error {
		cancelWorkers()
		shutdownErr := instance.Shutdown(ctx)
		select {
		case <-workerDone:
		case <-ctx.Done():
			// Closing the pool while the worker may still be using it would fail
			// an in-flight cleanup, so the pool is left to the process exit.
			return errors.Join(shutdownErr, fmt.Errorf("stop storage cleanup worker: %w", ctx.Err()))
		}
		db.Close()
		return shutdownErr
	}}, nil
}
