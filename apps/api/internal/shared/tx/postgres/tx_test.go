package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type transactionFake struct {
	pgx.Tx
	commits          int
	rollbacks        int
	commitErr        error
	rollbackCtx      context.Context
	rollbackCtxErr   error
	rollbackDeadline bool
}

func (tx *transactionFake) Commit(context.Context) error {
	tx.commits++
	return tx.commitErr
}

func (tx *transactionFake) Rollback(ctx context.Context) error {
	tx.rollbacks++
	tx.rollbackCtx = ctx
	tx.rollbackCtxErr = ctx.Err()
	_, tx.rollbackDeadline = ctx.Deadline()
	return nil
}

type poolFake struct {
	tx       *transactionFake
	begin    int
	beginErr error
}

func (pool *poolFake) Begin(context.Context) (pgx.Tx, error) {
	pool.begin++
	if pool.beginErr != nil {
		return nil, pool.beginErr
	}
	return pool.tx, nil
}

func TestWithinCommitsOnSuccess(t *testing.T) {
	pool := &poolFake{tx: &transactionFake{}}
	manager := NewPostgresManager(pool)

	if err := manager.Within(context.Background(), func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if pool.begin != 1 || pool.tx.commits != 1 || pool.tx.rollbacks != 0 {
		t.Fatalf("begin=%d commits=%d rollbacks=%d", pool.begin, pool.tx.commits, pool.tx.rollbacks)
	}
}

func TestWithinRollsBackOnError(t *testing.T) {
	pool := &poolFake{tx: &transactionFake{}}
	manager := NewPostgresManager(pool)
	want := errors.New("work failed")

	if err := manager.Within(context.Background(), func(context.Context) error { return want }); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if pool.tx.commits != 0 || pool.tx.rollbacks != 1 {
		t.Fatalf("commits=%d rollbacks=%d", pool.tx.commits, pool.tx.rollbacks)
	}
}

func TestWithinReusesNestedTransaction(t *testing.T) {
	pool := &poolFake{tx: &transactionFake{}}
	manager := NewPostgresManager(pool)

	err := manager.Within(context.Background(), func(ctx context.Context) error {
		return manager.Within(ctx, func(context.Context) error { return nil })
	})
	if err != nil {
		t.Fatal(err)
	}
	if pool.begin != 1 || pool.tx.commits != 1 || pool.tx.rollbacks != 0 {
		t.Fatalf("begin=%d commits=%d rollbacks=%d", pool.begin, pool.tx.commits, pool.tx.rollbacks)
	}
}

func TestWithinRepanicsAfterRollback(t *testing.T) {
	pool := &poolFake{tx: &transactionFake{}}
	manager := NewPostgresManager(pool)
	want := "panic value"

	defer func() {
		if recovered := recover(); recovered != want {
			t.Fatalf("panic = %v, want %v", recovered, want)
		}
		if pool.tx.rollbacks != 1 || pool.tx.commits != 0 {
			t.Fatalf("commits=%d rollbacks=%d", pool.tx.commits, pool.tx.rollbacks)
		}
	}()
	_ = manager.Within(context.Background(), func(context.Context) error {
		panic(want)
	})
}

func TestWithinReturnsBeginErrorWithoutCallback(t *testing.T) {
	want := errors.New("begin failed")
	pool := &poolFake{tx: &transactionFake{}, beginErr: want}
	manager := NewPostgresManager(pool)
	called := false

	err := manager.Within(context.Background(), func(context.Context) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("error=%v called=%v", err, called)
	}
	if pool.tx.commits != 0 || pool.tx.rollbacks != 0 {
		t.Fatalf("commits=%d rollbacks=%d", pool.tx.commits, pool.tx.rollbacks)
	}
}

func TestWithinRollsBackWhenCommitFails(t *testing.T) {
	commitErr := errors.New("commit failed")
	pool := &poolFake{tx: &transactionFake{commitErr: commitErr}}
	manager := NewPostgresManager(pool)

	err := manager.Within(context.Background(), func(context.Context) error { return nil })
	if err == nil {
		t.Fatal("expected commit error")
	}
	if pool.tx.commits != 1 || pool.tx.rollbacks != 1 {
		t.Fatalf("commits=%d rollbacks=%d", pool.tx.commits, pool.tx.rollbacks)
	}
}

func TestWithinRollsBackWithCleanupContextAfterCancellation(t *testing.T) {
	pool := &poolFake{tx: &transactionFake{}}
	manager := NewPostgresManager(pool)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	want := errors.New("work failed")

	if err := manager.Within(ctx, func(context.Context) error { return want }); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if pool.tx.rollbacks != 1 || pool.tx.rollbackCtx == nil {
		t.Fatalf("rollbacks=%d ctx=%v", pool.tx.rollbacks, pool.tx.rollbackCtx)
	}
	if pool.tx.rollbackCtxErr != nil {
		t.Fatalf("rollback context was canceled: %v", pool.tx.rollbackCtxErr)
	}
	if !pool.tx.rollbackDeadline {
		t.Fatal("rollback context has no timeout")
	}
}

type dbtxFake struct {
	execs     int
	queries   int
	queryRows int
}

func (db *dbtxFake) Exec(context.Context, string, ...interface{}) (pgconn.CommandTag, error) {
	db.execs++
	return pgconn.CommandTag{}, nil
}

func (db *dbtxFake) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	db.queries++
	return nil, nil
}

func (db *dbtxFake) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	db.queryRows++
	return nil
}

func TestContextDBTXUsesFallbackAndTransactionFromContext(t *testing.T) {
	fallback := &dbtxFake{}
	database := NewContextDBTX(fallback)

	if _, err := database.Exec(context.Background(), "query"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Query(context.Background(), "query"); err != nil {
		t.Fatal(err)
	}
	if row := database.QueryRow(context.Background(), "query"); row != nil {
		t.Fatalf("row = %v", row)
	}
	if fallback.execs != 1 || fallback.queries != 1 || fallback.queryRows != 1 {
		t.Fatalf("fallback = %+v", fallback)
	}

	transaction := &dbtxFake{}
	ctx := context.WithValue(context.Background(), contextKey{}, transaction)
	if _, err := database.Exec(ctx, "query"); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Query(ctx, "query"); err != nil {
		t.Fatal(err)
	}
	if row := database.QueryRow(ctx, "query"); row != nil {
		t.Fatalf("row = %v", row)
	}
	if transaction.execs != 1 || transaction.queries != 1 || transaction.queryRows != 1 {
		t.Fatalf("transaction = %+v", transaction)
	}
	if fallback.execs != 1 || fallback.queries != 1 || fallback.queryRows != 1 {
		t.Fatalf("fallback changed in transaction = %+v", fallback)
	}
}
