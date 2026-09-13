package tx

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

type transactionFake struct {
	pgx.Tx
	commits   int
	rollbacks int
	commitErr error
}

func (tx *transactionFake) Commit(context.Context) error {
	tx.commits++
	return tx.commitErr
}

func (tx *transactionFake) Rollback(context.Context) error {
	tx.rollbacks++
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
