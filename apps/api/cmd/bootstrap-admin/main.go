package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/db/connection"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/pkg/bootstrap"
	"github.com/zchelalo/comledge/apps/api/pkg/firstadmin"
)

const defaultEnvFile = "/etc/comledge/first-admin.env"

func main() {
	if err := run(); err != nil {
		log.Fatalf("bootstrap-admin: %v", err)
	}
}

func run() error {
	cfg := bootstrap.Config{
		Environment:   os.Getenv("ENVIRONMENT"),
		DBHost:        os.Getenv("DB_HOST"),
		DBUser:        os.Getenv("DB_USER"),
		DBPass:        os.Getenv("DB_PASS"),
		DBName:        os.Getenv("DB_NAME"),
		DBPort:        atoiDefault(os.Getenv("DB_PORT"), 5432),
		DBSSLMode:     os.Getenv("DB_SSLMODE"),
		DBSSLRootCert: os.Getenv("DB_SSLROOTCERT"),
	}
	dsn, err := bootstrap.PostgresDSN(cfg)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := connection.NewPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	envFile := os.Getenv("FIRST_ADMIN_ENV_FILE")
	if envFile == "" {
		envFile = defaultEnvFile
	}

	input, loadErr := firstadmin.LoadFile(envFile)
	var candidate *firstadmin.Input
	switch {
	case loadErr == nil:
		candidate = &input
	case errors.Is(loadErr, firstadmin.ErrEnvFileMissing):
		log.Printf("no first admin file at %s; continuing only if a superadmin already exists", envFile)
	default:
		return loadErr
	}

	result, err := firstadmin.Provision(ctx, pool, candidate, password.NewBcryptHasher(12))
	if err != nil {
		return err
	}
	if result.Created {
		log.Printf("initial superadmin created (%s)", result.UserID)
	} else {
		log.Printf("active superadmin already present; no changes made")
	}
	return nil
}

func atoiDefault(raw string, fallback int) int {
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
