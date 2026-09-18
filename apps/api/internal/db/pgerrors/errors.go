package pgerrors

import (
	"errors"
	"net"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func Map(op string, err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505", "23503":
			return apperror.Wrap(
				op,
				apperror.Conflict,
				"persistence_conflict",
				"the requested operation conflicts with existing data",
				err,
			)
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) || errors.Is(err, pgx.ErrTxClosed) {
		return apperror.Wrap(
			op,
			apperror.Unavailable,
			"persistence_unavailable",
			"the persistence service is unavailable",
			err,
		)
	}
	return apperror.Wrap(op, apperror.Internal, "persistence_error", "a persistence error occurred", err)
}
