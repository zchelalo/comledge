package list

import (
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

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
	if cmd.Sort != "" && cmd.Sort != "updated" {
		return ports.ArticleListQuery{}, "", ErrInvalidSort
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return ports.ArticleListQuery{}, "", err
	}
	query := ports.ArticleListQuery{
		ActorID:     actor,
		Collection:  collection,
		Sort:        cmd.Sort,
		Search:      cmd.Search,
		InContent:   cmd.InContent,
		Cursor:      cmd.Cursor,
		Limit:       scanLimit(cmd.Limit),
		SectionNone: cmd.SectionNone,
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
	return limit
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
	sort string,
) (string, string) {
	if len(items) == 0 {
		return "", ""
	}
	first := items[0].Article.ID().UUID()
	last := items[len(items)-1].Article.ID().UUID()
	firstUpdatedAt := collectionCursorTime(items[0].Article, collection, sort)
	lastUpdatedAt := collectionCursorTime(items[len(items)-1].Article, collection, sort)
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

func collectionCursorTime(article domain.Article, collection domain.ArticleCollection, sort string) *time.Time {
	if collection != domain.ArticleCollectionContinue && sort != "updated" {
		return nil
	}
	value := article.UpdatedAt().UTC()
	return &value
}
