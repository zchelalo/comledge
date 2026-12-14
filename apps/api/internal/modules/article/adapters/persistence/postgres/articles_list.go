package postgres

import (
	"context"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

func (r *ArticleRepository) List(c context.Context, q ports.ArticleListQuery) (ports.ArticleListResult, error) {
	if q.Limit <= 0 {
		return ports.ArticleListResult{}, apperror.ErrInvalidLimit
	}
	direction := ""
	var cursorID uuid.UUID
	var filtersCursorUpdatedAt *time.Time
	if q.Cursor != "" {
		cursor, err := decodeArticleCursor(q.Cursor)
		if err != nil {
			return ports.ArticleListResult{}, err
		}
		direction, cursorID = cursor.Direction, cursor.ID
		if (q.Collection == domain.ArticleCollectionContinue || q.Sort == "updated") && cursor.UpdatedAt == nil {
			return ports.ArticleListResult{}, apperror.ErrInvalidCursor
		}
		filtersCursorUpdatedAt = cursor.UpdatedAt
	}

	var rows []articleListRow
	filters := articleFilters(q)
	filters.CursorUpdatedAt = nts(filtersCursorUpdatedAt)
	if direction == "previous" {
		previous, err := r.q.ListArticlesPrevious(
			c,
			articledb.ListArticlesPreviousParams{
				SectionID:       filters.SectionID,
				SectionNone:     filters.SectionNone,
				ArticleTypeID:   filters.ArticleTypeID,
				ArticleLevelID:  filters.ArticleLevelID,
				OwnerID:         filters.OwnerID,
				Collection:      filters.Collection,
				Sort:            filters.Sort,
				ActorID:         filters.ActorID,
				CursorUpdatedAt: filters.CursorUpdatedAt,
				CursorID:        cursorID,
				Search:          filters.Search,
				InContent:       filters.InContent,
				AllowAllView:    filters.AllowAllView,
				ViewTypeIds:     filters.ViewTypeIds,
				ViewLevelIds:    filters.ViewLevelIds,
				AllowAllEdit:    filters.AllowAllEdit,
				EditTypeIds:     filters.EditTypeIds,
				EditLevelIds:    filters.EditLevelIds,
				LimitCount:      filters.LimitCount,
			},
		)
		if err != nil {
			return ports.ArticleListResult{}, pgerrors.Map("article.ArticleRepository.List", err)
		}
		rows = make([]articleListRow, 0, len(previous))
		for _, row := range previous {
			rows = append(rows, articleListRow{
				article:      articleFromPreviousRow(row),
				articleType:  articleTypeFromPreviousRow(row),
				articleLevel: articleLevelFromPreviousRow(row),
				section:      articleSectionFromPreviousRow(row),
				title:        row.Title,
			})
		}
	} else {
		if direction == "next" {
			filters.CursorID = &cursorID
		}
		forward, err := r.q.ListArticles(c, filters)
		if err != nil {
			return ports.ArticleListResult{}, pgerrors.Map("article.ArticleRepository.List", err)
		}
		rows = make([]articleListRow, 0, len(forward))
		for _, row := range forward {
			rows = append(rows, articleListRow{
				article:      articleFromListRow(row),
				articleType:  articleTypeFromListRow(row),
				articleLevel: articleLevelFromListRow(row),
				section:      articleSectionFromListRow(row),
				title:        row.Title,
			})
		}
	}

	more := len(rows) > int(q.Limit)
	if more {
		rows = rows[:q.Limit]
	}
	if direction == "previous" {
		reverseArticleRows(rows)
	}
	next, prev := articleCursors(rows, direction, more, q.Collection, q.Sort)
	items := make([]ports.ArticleListItem, 0, len(rows))
	for _, row := range rows {
		article, err := articleFrom(row.article)
		if err != nil {
			return ports.ArticleListResult{}, apperror.ErrMapping.At("article.ArticleRepository.List").Because(err)
		}
		articleType, err := typeFrom(row.articleType)
		if err != nil {
			return ports.ArticleListResult{}, apperror.ErrMapping.At("article.ArticleRepository.List.type").Because(err)
		}
		articleLevel, err := levelFrom(row.articleLevel)
		if err != nil {
			return ports.ArticleListResult{}, apperror.ErrMapping.At("article.ArticleRepository.List.level").Because(err)
		}
		var section *domain.Section
		if row.section != nil {
			value, sectionErr := sectionFrom(*row.section)
			if sectionErr != nil {
				return ports.ArticleListResult{}, apperror.ErrMapping.At("article.ArticleRepository.List.section").Because(sectionErr)
			}
			section = &value
		}
		items = append(items, ports.ArticleListItem{
			Article:      article,
			ArticleType:  articleType,
			ArticleLevel: articleLevel,
			Section:      section,
			Title:        row.title,
		})
	}
	return ports.ArticleListResult{Items: items, NextCursor: next, PrevCursor: prev}, nil
}
