package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type creationAttemptQueries interface {
	ReserveCreationAttempt(
		context.Context,
		articledb.ReserveCreationAttemptParams,
	) (int64, error)
	SetCreationAttemptResultSnapshot(
		context.Context,
		articledb.SetCreationAttemptResultSnapshotParams,
	) (int64, error)
	GetCreationAttempt(
		context.Context,
		articledb.GetCreationAttemptParams,
	) (articledb.GetCreationAttemptRow, error)
}

type CreationAttemptRepository struct{ q creationAttemptQueries }

func NewCreationAttemptRepository(db articledb.DBTX) *CreationAttemptRepository {
	return &CreationAttemptRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.CreationAttemptStore = (*CreationAttemptRepository)(nil)

func (r *CreationAttemptRepository) Reserve(
	c context.Context,
	attempt ports.CreationAttempt,
) (bool, error) {
	rows, e := r.q.ReserveCreationAttempt(
		c,
		articledb.ReserveCreationAttemptParams{
			ID:             attempt.ID,
			ActorID:        attempt.ActorID,
			IdempotencyKey: attempt.Key,
			BodyHash:       attempt.BodyHash,
			ArticleID:      attempt.ArticleID,
			VersionID:      attempt.VersionID,
		},
	)
	if e != nil {
		return false, pgerrors.Map("article.CreationAttemptRepository.Reserve", e)
	}
	return rows > 0, nil
}

func (r *CreationAttemptRepository) SetResultSnapshot(
	c context.Context,
	actorID uuid.UUID,
	key uuid.UUID,
	snapshot []byte,
) error {
	rows, e := r.q.SetCreationAttemptResultSnapshot(
		c,
		articledb.SetCreationAttemptResultSnapshotParams{
			ActorID:        actorID,
			IdempotencyKey: key,
			ResultSnapshot: snapshot,
		},
	)
	if e != nil {
		return pgerrors.Map("article.CreationAttemptRepository.SetResultSnapshot", e)
	}
	if rows == 0 {
		return apperror.ErrMapping.At("article.CreationAttemptRepository.SetResultSnapshot")
	}
	return nil
}

func (r *CreationAttemptRepository) ByActorAndKey(
	c context.Context,
	actorID uuid.UUID,
	key uuid.UUID,
) (ports.CreationAttempt, error) {
	row, e := r.q.GetCreationAttempt(
		c,
		articledb.GetCreationAttemptParams{ActorID: actorID, IdempotencyKey: key},
	)
	if e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			return ports.CreationAttempt{}, ports.ErrCreationAttemptNotFound.
				At("article.CreationAttemptRepository.ByActorAndKey").
				Because(e)
		}
		return ports.CreationAttempt{}, pgerrors.Map(
			"article.CreationAttemptRepository.ByActorAndKey",
			e,
		)
	}
	return ports.CreationAttempt{
		ID:             row.ID,
		ActorID:        row.ActorID,
		Key:            row.IdempotencyKey,
		BodyHash:       row.BodyHash,
		ArticleID:      row.ArticleID,
		VersionID:      row.VersionID,
		ResultSnapshot: row.ResultSnapshot,
	}, nil
}
