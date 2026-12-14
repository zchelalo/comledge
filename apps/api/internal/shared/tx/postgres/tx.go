package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
)

type DBTX interface {
	Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error)
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
	QueryRow(context.Context, string, ...interface{}) pgx.Row
}

type contextKey struct{}

type ContextDBTX struct {
	fallback DBTX
}

func NewContextDBTX(fallback DBTX) *ContextDBTX {
	return &ContextDBTX{fallback: fallback}
}

func (db *ContextDBTX) current(ctx context.Context) DBTX {
	if database, ok := ctx.Value(contextKey{}).(DBTX); ok && database != nil {
		return database
	}
	return db.fallback
}

func (db *ContextDBTX) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return db.current(ctx).Exec(ctx, sql, args...)
}

func (db *ContextDBTX) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return db.current(ctx).Query(ctx, sql, args...)
}

func (db *ContextDBTX) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return db.current(ctx).QueryRow(ctx, sql, args...)
}

type PostgresManager struct {
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	}
}

func NewPostgresManager(
	pool interface {
		Begin(context.Context) (pgx.Tx, error)
	},
) *PostgresManager {
	return &PostgresManager{pool: pool}
}

var _ tx.Manager = (*PostgresManager)(nil)

func (manager *PostgresManager) Within(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(contextKey{}).(DBTX); ok {
		return fn(ctx)
	}
	tx, err := manager.pool.Begin(ctx)
	if err != nil {
		return pgerrors.Map("transaction.begin", err)
	}
	txCtx := context.WithValue(ctx, contextKey{}, tx)
	completed := false
	defer func() {
		if !completed {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = tx.Rollback(cleanupCtx)
		}
		if recovered := recover(); recovered != nil {
			panic(recovered)
		}
	}()
	if err = fn(txCtx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return pgerrors.Map("transaction.commit", err)
	}
	completed = true
	return nil
}
