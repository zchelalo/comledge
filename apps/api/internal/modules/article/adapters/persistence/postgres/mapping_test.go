package postgres

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func TestACLTimesRejectInvalidTimestamps(t *testing.T) {
	valid := pgtype.Timestamptz{Time: time.Unix(0, 0), Valid: true}

	_, _, err := aclTimes(
		"article.PermissionRepository.Test",
		pgtype.Timestamptz{},
		valid,
	)
	if !errors.Is(err, apperror.ErrMapping) {
		t.Fatalf("error = %v, want ErrMapping", err)
	}
	mapped, ok := apperror.As(err)
	if !ok || mapped.Op != "article.PermissionRepository.Test" {
		t.Fatalf("error = %#v, want the mapper operation", err)
	}
}

func TestACLTimesRejectsInvalidUpdatedTimestamp(t *testing.T) {
	valid := pgtype.Timestamptz{Time: time.Unix(0, 0), Valid: true}

	_, _, err := aclTimes(
		"article.PermissionRepository.Test",
		valid,
		pgtype.Timestamptz{},
	)
	if !errors.Is(err, apperror.ErrMapping) {
		t.Fatalf("error = %v, want ErrMapping", err)
	}
}
