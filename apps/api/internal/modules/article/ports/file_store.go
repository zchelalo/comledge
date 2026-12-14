package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type FileStore interface {
	Create(ctx context.Context, file domain.ArticleFile) error
	ByID(ctx context.Context, id domain.ArticleFileID) (domain.ArticleFile, error)
	ByIDForUpdate(ctx context.Context, id domain.ArticleFileID) (domain.ArticleFile, error)
	AvailableByIDsForArticle(
		ctx context.Context,
		articleID domain.ArticleID,
		ids []domain.ArticleFileID,
	) ([]domain.ArticleFile, error)
	ListByArticle(
		ctx context.Context,
		articleID domain.ArticleID,
		cursor string,
		limit int32,
	) ([]domain.ArticleFile, string, error)
	ListByArticleAndIDs(
		ctx context.Context,
		articleID domain.ArticleID,
		ids []domain.ArticleFileID,
	) ([]domain.ArticleFile, error)
	ListStaleForCleanup(
		ctx context.Context,
		olderThan time.Time,
		retryBefore time.Time,
		limit int32,
	) ([]domain.ArticleFile, error)
	ListStaleInlineImagesForCleanup(
		ctx context.Context,
		olderThan time.Time,
		limit int32,
	) ([]domain.ArticleFile, error)
	Update(ctx context.Context, file domain.ArticleFile) error
	ListStorageDeletionCandidates(
		ctx context.Context,
		dueBefore time.Time,
		limit int32,
	) ([]domain.StorageDeletionCandidate, error)
	ClaimStorageDeletion(
		ctx context.Context,
		candidate domain.StorageDeletionCandidate,
		claimedUntil, now time.Time,
	) (bool, error)
	CompleteStorageDeletion(
		ctx context.Context,
		candidate domain.StorageDeletionCandidate,
		claimedUntil, now time.Time,
	) (bool, error)
	DeferStorageDeletion(
		ctx context.Context,
		candidate domain.StorageDeletionCandidate,
		claimedUntil, retryAt, now time.Time,
	) (bool, error)
}
