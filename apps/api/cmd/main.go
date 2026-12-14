package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/bootstrap"
	"go.uber.org/zap"
)

func main() {
	cfg, err := bootstrap.LoadConfig(".env")
	if err != nil {
		panic(err)
	}
	log := bootstrap.GetLogger()
	defer bootstrap.SyncLogger()

	app, err := bootstrap.InitApp(log, cfg)
	if err != nil {
		log.Fatal("cannot initialize application", zap.Error(err))
	}

	errors := make(chan error, 1)
	go func() {
		log.Info("server starting", zap.Int("port", cfg.Port))
		if err := app.Server.Start(); err != nil && err != http.ErrServerClosed {
			errors <- err
		}
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case signal := <-signals:
		log.Info("signal received, shutting down", zap.String("signal", signal.String()))
	case err := <-errors:
		log.Error("server error", zap.Error(err))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Cleanup(ctx); err != nil {
		log.Error("application cleanup failed", zap.Error(err))
	}
}
