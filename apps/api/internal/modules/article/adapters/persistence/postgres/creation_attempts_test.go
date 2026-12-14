package postgres

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type creationAttemptQueriesStub struct {
	creationAttemptQueries
	err error
}

func (stub creationAttemptQueriesStub) GetCreationAttempt(
	context.Context,
	articledb.GetCreationAttemptParams,
) (articledb.GetCreationAttemptRow, error) {
	return articledb.GetCreationAttemptRow{}, stub.err
}

func TestCreationAttemptByActorAndKeyMapsMissingRow(t *testing.T) {
	repository := &CreationAttemptRepository{
		q: creationAttemptQueriesStub{err: pgx.ErrNoRows},
	}

	_, err := repository.ByActorAndKey(
		context.Background(),
		uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		uuid.MustParse("00000000-0000-7000-8000-000000000002"),
	)

	if !errors.Is(err, ports.ErrCreationAttemptNotFound) {
		t.Fatalf("error = %v, want the typed missing attempt", err)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("the driver cause was not preserved")
	}
}

func TestCreationAttemptByActorAndKeyKeepsUnexpectedFailure(t *testing.T) {
	cause := errors.New("connection reset")
	repository := &CreationAttemptRepository{
		q: creationAttemptQueriesStub{err: cause},
	}

	_, err := repository.ByActorAndKey(
		context.Background(),
		uuid.MustParse("00000000-0000-7000-8000-000000000001"),
		uuid.MustParse("00000000-0000-7000-8000-000000000002"),
	)

	if errors.Is(err, ports.ErrCreationAttemptNotFound) {
		t.Fatalf("error = %v, an unexpected failure is not a missing attempt", err)
	}
	assertPersistenceError(t, err, "article.CreationAttemptRepository.ByActorAndKey", cause)
}
