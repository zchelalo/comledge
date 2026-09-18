package list

import (
	"context"
	"errors"
	"time"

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

const maxScanBatches = 20

type Result struct {
	Items      []ports.ArticleListItem
	NextCursor string
	PrevCursor string
}

type UseCase struct {
	articles   ports.ArticleStore
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(articles ports.ArticleStore, catalog ports.CatalogStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{articles: articles, catalog: catalog, authorizer: authorizer}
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

	items := make([]ports.ArticleListItem, 0, cmd.Limit)
	typeCache := make(map[domain.ArticleTypeID]domain.ArticleType)
	continuation := cmd.Cursor
	hasMore := false
	for batch := 0; batch < maxScanBatches && len(items) < int(cmd.Limit); batch++ {
		query.Cursor = continuation
		result, err := uc.articles.List(ctx, query)
		if err != nil {
			return Result{}, err
		}

		visibleBatch := make([]ports.ArticleListItem, 0, len(result.Items))
		for index, item := range result.Items {
			articleType, ok := typeCache[item.Article.ArticleTypeID()]
			if !ok {
				articleType, err = uc.catalog.ArticleTypeByID(ctx, item.Article.ArticleTypeID())
				if err != nil {
					return Result{}, err
				}
				typeCache[item.Article.ArticleTypeID()] = articleType
			}
			if err = uc.authorizer.CheckVisibleArticle(ctx, actor, item.Article, articleType, permissions.ArticleView); err != nil {
				if errors.Is(err, ports.ErrArticleNotFound) {
					continue
				}
				return Result{}, err
			}
			if query.Collection == domain.ArticleCollectionContinue {
				if err = uc.authorizer.CheckVisibleArticle(ctx, actor, item.Article, articleType, permissions.ArticleEdit); err != nil {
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
	}
	if len(items) < int(cmd.Limit) {
		hasMore = false
	}

	next, prev := resultCursors(items, direction, cmd.Cursor != "", hasMore, query.Collection)
	return Result{Items: items, NextCursor: next, PrevCursor: prev}, nil
}

func articleQuery(cmd Command) (ports.ArticleListQuery, string, error) {
	direction := ""
	if cmd.Cursor != "" {
		var err error
		direction, _, err = pagination.DecodeDirected(cmd.Cursor)
		if err != nil {
			return ports.ArticleListQuery{}, "", err
		}
	}
	collection, ok := domain.ParseArticleCollection(cmd.Collection)
	if !ok {
		return ports.ArticleListQuery{}, "", ErrInvalidCollection
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return ports.ArticleListQuery{}, "", err
	}
	query := ports.ArticleListQuery{
		ActorID:    actor,
		Collection: collection,
		Search:     cmd.Search,
		InContent:  cmd.InContent,
		Cursor:     cmd.Cursor,
		Limit:      scanLimit(cmd.Limit),
	}
	if cmd.SectionID != nil {
		id, err := domain.NewSectionID(*cmd.SectionID)
		if err != nil {
			return ports.ArticleListQuery{}, "", err
		}
		query.SectionID = &id
	}
	if cmd.ArticleTypeID != nil {
		id, err := domain.NewArticleTypeID(*cmd.ArticleTypeID)
		if err != nil {
			return ports.ArticleListQuery{}, "", err
		}
		query.ArticleTypeID = &id
	}
	if cmd.ArticleLevelID != nil {
		id, err := domain.NewArticleLevelID(*cmd.ArticleLevelID)
		if err != nil {
			return ports.ArticleListQuery{}, "", err
		}
		query.ArticleLevelID = &id
	}
	return query, direction, nil
}

func scanLimit(limit int32) int32 {
	if limit*4 > 50 {
		return limit * 4
	}
	return 50
}

func continuationFor(result ports.ArticleListResult, direction string) string {
	if direction == pagination.DirectionPrevious {
		return result.PrevCursor
	}
	return result.NextCursor
}

func resultCursors(
	items []ports.ArticleListItem,
	direction string,
	hadCursor bool,
	hasMore bool,
	collection domain.ArticleCollection,
) (string, string) {
	if len(items) == 0 {
		return "", ""
	}
	first := items[0].Article.ID().UUID()
	last := items[len(items)-1].Article.ID().UUID()
	firstUpdatedAt := collectionCursorTime(items[0].Article, collection)
	lastUpdatedAt := collectionCursorTime(items[len(items)-1].Article, collection)
	if direction == pagination.DirectionPrevious {
		next := pagination.EncodeDirectedAt(pagination.DirectionNext, last, lastUpdatedAt)
		prev := ""
		if hasMore {
			prev = pagination.EncodeDirectedAt(pagination.DirectionPrevious, first, firstUpdatedAt)
		}
		return next, prev
	}
	next, prev := "", ""
	if hasMore {
		next = pagination.EncodeDirectedAt(pagination.DirectionNext, last, lastUpdatedAt)
	}
	if hadCursor {
		prev = pagination.EncodeDirectedAt(pagination.DirectionPrevious, first, firstUpdatedAt)
	}
	return next, prev
}

func collectionCursorTime(article domain.Article, collection domain.ArticleCollection) *time.Time {
	if collection != domain.ArticleCollectionContinue {
		return nil
	}
	value := article.UpdatedAt().UTC()
	return &value
}
