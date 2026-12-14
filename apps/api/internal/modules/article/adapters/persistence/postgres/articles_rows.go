package postgres

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

func articleCursors(
	rows []articleListRow,
	direction string,
	more bool,
	collection domain.ArticleCollection,
	sort string,
) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	next, prev := "", ""
	firstTime := articleCursorTime(rows[0], collection, sort)
	lastTime := articleCursorTime(rows[len(rows)-1], collection, sort)
	if direction == "next" {
		prev = encodeArticleCursor("previous", rows[0].article.ID, firstTime)
		if more {
			next = encodeArticleCursor("next", rows[len(rows)-1].article.ID, lastTime)
		}
	} else if direction == "previous" {
		next = encodeArticleCursor("next", rows[len(rows)-1].article.ID, lastTime)
		if more {
			prev = encodeArticleCursor("previous", rows[0].article.ID, firstTime)
		}
	} else if more {
		next = encodeArticleCursor("next", rows[len(rows)-1].article.ID, lastTime)
	}
	return next, prev
}

func articleCursorTime(row articleListRow, collection domain.ArticleCollection, sort string) *time.Time {
	if (collection != domain.ArticleCollectionContinue && sort != "updated") || !row.article.UpdatedAt.Valid {
		return nil
	}
	value := row.article.UpdatedAt.Time.UTC()
	return &value
}

func reverseArticleRows(rows []articleListRow) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}

func articleFilters(q ports.ArticleListQuery) articledb.ListArticlesParams {
	return articledb.ListArticlesParams{
		SectionID:      sectionUUID(q.SectionID),
		SectionNone:    q.SectionNone,
		ArticleTypeID:  articleTypeUUID(q.ArticleTypeID),
		ArticleLevelID: articleLevelUUID(q.ArticleLevelID),
		OwnerID:        userUUID(q.OwnerID),
		Collection:     q.Collection.String(),
		Sort:           q.Sort,
		ActorID:        q.ActorID.UUID(),
		Search:         searchText(q.Search),
		InContent:      q.InContent,
		AllowAllView:   q.AllowAllView,
		ViewTypeIds:    articleTypeUUIDs(q.ViewTypeIDs),
		ViewLevelIds:   articleLevelUUIDs(q.ViewLevelIDs),
		AllowAllEdit:   q.AllowAllEdit,
		EditTypeIds:    articleTypeUUIDs(q.EditTypeIDs),
		EditLevelIds:   articleLevelUUIDs(q.EditLevelIDs),
		LimitCount:     q.Limit + 1,
	}
}

func articleFromListRow(row articledb.ListArticlesRow) articledb.Article {
	return articledb.Article{
		ID:                 row.ID,
		Slug:               row.Slug,
		ArticleTypeID:      row.ArticleTypeID,
		ArticleLevelID:     row.ArticleLevelID,
		SectionID:          row.SectionID,
		CreatedBy:          row.CreatedBy,
		OwnerID:            row.OwnerID,
		PublishedVersionID: row.PublishedVersionID,
		DraftVersionID:     row.DraftVersionID,
		SortOrder:          row.SortOrder,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
		ArchivedAt:         row.ArchivedAt,
		DeletedAt:          row.DeletedAt,
	}
}

func articleFromPreviousRow(row articledb.ListArticlesPreviousRow) articledb.Article {
	return articledb.Article{
		ID:                 row.ID,
		Slug:               row.Slug,
		ArticleTypeID:      row.ArticleTypeID,
		ArticleLevelID:     row.ArticleLevelID,
		SectionID:          row.SectionID,
		CreatedBy:          row.CreatedBy,
		OwnerID:            row.OwnerID,
		PublishedVersionID: row.PublishedVersionID,
		DraftVersionID:     row.DraftVersionID,
		SortOrder:          row.SortOrder,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
		ArchivedAt:         row.ArchivedAt,
		DeletedAt:          row.DeletedAt,
	}
}

func articleTypeFromListRow(row articledb.ListArticlesRow) articledb.ArticleType {
	return articledb.ArticleType{
		ID:                        row.ArticleTypeID,
		Key:                       row.TypeKey,
		Name:                      row.TypeName,
		Description:               row.TypeDescription,
		OwnerCanEdit:              row.TypeOwnerCanEdit,
		OwnerCanManagePermissions: row.TypeOwnerCanManagePermissions,
		RequiresPublication:       row.TypeRequiresPublication,
		CreatedAt:                 row.TypeCreatedAt,
		UpdatedAt:                 row.TypeUpdatedAt,
	}
}

func articleTypeFromPreviousRow(row articledb.ListArticlesPreviousRow) articledb.ArticleType {
	return articledb.ArticleType{
		ID:                        row.ArticleTypeID,
		Key:                       row.TypeKey,
		Name:                      row.TypeName,
		Description:               row.TypeDescription,
		OwnerCanEdit:              row.TypeOwnerCanEdit,
		OwnerCanManagePermissions: row.TypeOwnerCanManagePermissions,
		RequiresPublication:       row.TypeRequiresPublication,
		CreatedAt:                 row.TypeCreatedAt,
		UpdatedAt:                 row.TypeUpdatedAt,
	}
}

func articleLevelFromListRow(row articledb.ListArticlesRow) articledb.ArticleLevel {
	return articledb.ArticleLevel{
		ID: row.ArticleLevelID, Key: row.LevelKey, Name: row.LevelName,
		Description: pgtype.Text{String: row.LevelDescription, Valid: true}, SortOrder: row.LevelSortOrder,
		CreatedAt: row.LevelCreatedAt, UpdatedAt: row.LevelUpdatedAt,
	}
}

func articleLevelFromPreviousRow(row articledb.ListArticlesPreviousRow) articledb.ArticleLevel {
	return articledb.ArticleLevel{
		ID: row.ArticleLevelID, Key: row.LevelKey, Name: row.LevelName,
		Description: pgtype.Text{String: row.LevelDescription, Valid: true}, SortOrder: row.LevelSortOrder,
		CreatedAt: row.LevelCreatedAt, UpdatedAt: row.LevelUpdatedAt,
	}
}

func articleSectionFromListRow(row articledb.ListArticlesRow) *articledb.Section {
	if row.SectionID == nil || !row.SectionName.Valid || !row.SectionSlug.Valid || row.SectionCreatedBy == nil {
		return nil
	}
	return &articledb.Section{
		ID: *row.SectionID, ParentID: row.SectionParentID, Name: row.SectionName.String,
		Slug: row.SectionSlug.String, Description: row.SectionDescription,
		SortOrder: row.SectionSortOrder.Int32, CreatedBy: *row.SectionCreatedBy,
		CreatedAt: row.SectionCreatedAt, UpdatedAt: row.SectionUpdatedAt,
	}
}

func articleSectionFromPreviousRow(row articledb.ListArticlesPreviousRow) *articledb.Section {
	if row.SectionID == nil || !row.SectionName.Valid || !row.SectionSlug.Valid || row.SectionCreatedBy == nil {
		return nil
	}
	return &articledb.Section{
		ID: *row.SectionID, ParentID: row.SectionParentID, Name: row.SectionName.String,
		Slug: row.SectionSlug.String, Description: row.SectionDescription,
		SortOrder: row.SectionSortOrder.Int32, CreatedBy: *row.SectionCreatedBy,
		CreatedAt: row.SectionCreatedAt, UpdatedAt: row.SectionUpdatedAt,
	}
}
