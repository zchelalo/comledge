package list

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

var ErrInvalidCollection = apperror.New(
	apperror.InvalidArgument,
	"invalid_article_collection",
	"collection must be owned, continue, or contributed",
)

var ErrInvalidSort = apperror.New(
	apperror.InvalidArgument,
	"invalid_article_sort",
	"sort must be updated",
)

var ErrAuthorizationScanLimit = apperror.New(
	apperror.Unavailable,
	"article_list_authorization_scan_limit",
	"the article list could not be completed within the authorization scan budget",
)

const (
	pageScanBatches      = 3
	emptyPageScanBatches = 10
)

type Result struct {
	Items      []ports.ArticleListItem
	NextCursor string
	PrevCursor string
}

type UseCase struct {
	articles   ports.ArticleStore
	authorizer *authorize.Checker
}

func New(articles ports.ArticleStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{articles: articles, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	if cmd.Limit <= 0 {
		return Result{}, apperror.ErrInvalidLimit
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	query, direction, err := articleQuery(cmd)
	if err != nil {
		return Result{}, err
	}
	scopeActor, err := uc.authorizer.ScopeRules(ctx, actor)
	if err != nil {
		return Result{}, err
	}
	query.AllowAllView, query.ViewTypeIDs, query.ViewLevelIDs = uc.authorizer.CandidateScopes(
		scopeActor,
		permissions.ArticleView,
	)
	query.AllowAllEdit, query.EditTypeIDs, query.EditLevelIDs = uc.authorizer.CandidateScopes(
		scopeActor,
		permissions.ArticleEdit,
	)

	items := make([]ports.ArticleListItem, 0, cmd.Limit)
	continuation := cmd.Cursor
	hasMore := false
	for batch := 0; batch < emptyPageScanBatches && len(items) < int(cmd.Limit); batch++ {
		query.Cursor = continuation
		result, err := uc.articles.List(ctx, query)
		if err != nil {
			return Result{}, err
		}
		batchActor := scopeActor
		if len(result.Items) > 0 {
			articleIDs := make([]domain.ArticleID, 0, len(result.Items))
			for _, item := range result.Items {
				articleIDs = append(articleIDs, item.Article.ID())
			}
			batchActor, err = uc.authorizer.ArticleRulesForArticles(
				ctx,
				actor,
				articleIDs,
				scopeActor,
			)
			if err != nil {
				return Result{}, err
			}
		}

		visibleBatch := make([]ports.ArticleListItem, 0, len(result.Items))
		for index, item := range result.Items {
			if err = uc.authorizer.CheckVisibleArticleWithActor(
				ctx,
				batchActor,
				actor,
				item.Article,
				item.ArticleType,
				permissions.ArticleView,
			); err != nil {
				if errors.Is(err, ports.ErrArticleNotFound) {
					continue
				}
				return Result{}, err
			}
			if item.ArticleType.RequiresPublication() &&
				item.Article.PublishedVersionID() == nil {
				if err = uc.authorizer.CheckVisibleArticleWithActor(
					ctx,
					batchActor,
					actor,
					item.Article,
					item.ArticleType,
					permissions.ArticleEdit,
				); err != nil {
					if errors.Is(err, authorize.ErrForbidden) || errors.Is(err, ports.ErrArticleNotFound) {
						continue
					}
					return Result{}, err
				}
			}
			if query.Collection == domain.ArticleCollectionContinue {
				if err = uc.authorizer.CheckVisibleArticleWithActor(
					ctx,
					batchActor,
					actor,
					item.Article,
					item.ArticleType,
					permissions.ArticleEdit,
				); err != nil {
					if errors.Is(err, authorize.ErrForbidden) || errors.Is(err, ports.ErrArticleNotFound) {
						continue
					}
					return Result{}, err
				}
			}
			visibleBatch = append(visibleBatch, item)
			if direction != pagination.DirectionPrevious && len(items)+len(visibleBatch) == int(cmd.Limit) {
				hasMore = index < len(result.Items)-1 || continuationFor(result, direction) != ""
				break
			}
		}
		if direction == pagination.DirectionPrevious {
			items = append(visibleBatch, items...)
		} else {
			items = append(items, visibleBatch...)
		}
		if direction == pagination.DirectionPrevious && len(items) >= int(cmd.Limit) {
			hasMore = len(items) > int(cmd.Limit) || continuationFor(result, direction) != ""
			if len(items) > int(cmd.Limit) {
				items = items[len(items)-int(cmd.Limit):]
			}
			break
		}
		if len(items) == int(cmd.Limit) {
			break
		}
		continuation = continuationFor(result, direction)
		if continuation == "" {
			hasMore = false
			break
		}
		hasMore = true
		if len(items) > 0 && batch+1 >= pageScanBatches {
			break
		}
	}
	cappedWithMore := len(items) < int(cmd.Limit) && continuation != ""
	if len(items) == 0 && cappedWithMore {
		return Result{}, ErrAuthorizationScanLimit
	}
	if len(items) < int(cmd.Limit) && !cappedWithMore {
		hasMore = false
	}

	next, prev := resultCursors(items, direction, cmd.Cursor != "", hasMore, query.Collection, query.Sort)
	if cappedWithMore {
		if direction == pagination.DirectionPrevious {
			prev = continuation
		} else {
			next = continuation
		}
	}
	return Result{Items: items, NextCursor: next, PrevCursor: prev}, nil
}
