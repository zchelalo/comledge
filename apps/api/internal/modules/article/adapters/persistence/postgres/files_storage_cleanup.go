package postgres

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func (repository *FileRepository) ListStorageDeletionCandidates(
	ctx context.Context,
	dueBefore time.Time,
	limit int32,
) ([]domain.StorageDeletionCandidate, error) {
	if limit <= 0 {
		return nil, apperror.ErrInvalidLimit
	}
	rows, err := repository.q.ListDueArticleFileStorageDeletions(
		ctx,
		articledb.ListDueArticleFileStorageDeletionsParams{
			DueBefore:  ts(dueBefore),
			LimitCount: limit,
		},
	)
	if err != nil {
		return nil, pgerrors.Map("article.FileRepository.ListStorageDeletionCandidates", err)
	}
	candidates := make([]domain.StorageDeletionCandidate, 0, len(rows))
	for _, row := range rows {
		id, mappingErr := domain.NewArticleFileID(row.ID)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.FileRepository.ListStorageDeletionCandidates").Because(mappingErr)
		}
		dueAt, mappingErr := timeOf(row.StorageDeleteAfter)
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.FileRepository.ListStorageDeletionCandidates").Because(mappingErr)
		}
		candidates = append(candidates, domain.StorageDeletionCandidate{
			ID:          id,
			StoragePath: row.StoragePath,
			DeleteAfter: dueAt,
		})
	}
	return candidates, nil
}

func (repository *FileRepository) ClaimStorageDeletion(
	ctx context.Context,
	candidate domain.StorageDeletionCandidate,
	claimedUntil, now time.Time,
) (bool, error) {
	count, err := repository.q.ClaimArticleFileStorageDeletion(
		ctx,
		articledb.ClaimArticleFileStorageDeletionParams{
			ClaimedUntil: ts(claimedUntil),
			UpdatedAt:    ts(now),
			ID:           candidate.ID.UUID(),
			AttemptedAt:  ts(candidate.DeleteAfter),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.FileRepository.ClaimStorageDeletion", err)
	}
	return count > 0, nil
}

func (repository *FileRepository) CompleteStorageDeletion(
	ctx context.Context,
	candidate domain.StorageDeletionCandidate,
	claimedUntil, now time.Time,
) (bool, error) {
	count, err := repository.q.CompleteArticleFileStorageDeletion(
		ctx,
		articledb.CompleteArticleFileStorageDeletionParams{
			DeletedAt:   ts(now),
			UpdatedAt:   ts(now),
			ID:          candidate.ID.UUID(),
			AttemptedAt: ts(claimedUntil),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.FileRepository.CompleteStorageDeletion", err)
	}
	return count > 0, nil
}

func (repository *FileRepository) DeferStorageDeletion(
	ctx context.Context,
	candidate domain.StorageDeletionCandidate,
	claimedUntil, retryAt, now time.Time,
) (bool, error) {
	count, err := repository.q.DeferArticleFileStorageDeletion(
		ctx,
		articledb.DeferArticleFileStorageDeletionParams{
			RetryAt:     ts(retryAt),
			UpdatedAt:   ts(now),
			ID:          candidate.ID.UUID(),
			AttemptedAt: ts(claimedUntil),
		},
	)
	if err != nil {
		return false, pgerrors.Map("article.FileRepository.DeferStorageDeletion", err)
	}
	return count > 0, nil
}
