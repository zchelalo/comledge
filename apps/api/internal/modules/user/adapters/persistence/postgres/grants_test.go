package postgres

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type lockPermissionStub struct {
	grantQueries
	err error
}

func (stub lockPermissionStub) LockPermission(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.UUID{}, stub.err
}

func TestLockPermissionMapsMissingPermission(t *testing.T) {
	repository := &GrantRepository{q: lockPermissionStub{err: pgx.ErrNoRows}}
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())

	err := repository.LockPermission(context.Background(), permissionID)

	if !errors.Is(err, ports.ErrPermissionNotFound) {
		t.Fatalf("error = %v, want permission not found", err)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("the driver cause was not preserved")
	}
}

func TestLockPermissionMapsTransportFailure(t *testing.T) {
	repository := &GrantRepository{q: lockPermissionStub{err: errors.New("connection reset")}}
	permissionID, _ := domain.NewPermissionID(uuid.NewV7())

	err := repository.LockPermission(context.Background(), permissionID)

	if errors.Is(err, ports.ErrPermissionNotFound) {
		t.Fatalf("error = %v, a transport failure is not a missing permission", err)
	}
}

func TestRequiredTimesRejectInvalidTimestamps(t *testing.T) {
	_, _, err := requiredTimes(
		"user.GrantRepository.Test",
		pgtype.Timestamptz{},
		pgtype.Timestamptz{},
	)
	if !errors.Is(err, apperror.ErrMapping) {
		t.Fatalf("error = %v, want ErrMapping", err)
	}
	mapped, ok := apperror.As(err)
	if !ok || mapped.Op != "user.GrantRepository.Test" {
		t.Fatalf("error = %#v, want the mapper operation", err)
	}
}
