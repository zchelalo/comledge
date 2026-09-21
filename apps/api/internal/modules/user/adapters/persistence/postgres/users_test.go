package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
)

func TestMapUserWriteErrorMapsActiveEmailConstraint(t *testing.T) {
	err := mapUserWriteError(
		"user.UserRepository.Update",
		&pgconn.PgError{
			Code:           "23505",
			ConstraintName: "users_email_active_idx",
		},
	)

	if !errors.Is(err, ports.ErrEmailTaken) {
		t.Fatalf("mapUserWriteError() error = %v, want %v", err, ports.ErrEmailTaken)
	}
}
