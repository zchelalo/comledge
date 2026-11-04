package postgres

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type articleQueries interface {
	CreateArticle(context.Context, articledb.CreateArticleParams) error
	GetArticleByID(context.Context, uuid.UUID) (articledb.Article, error)
	GetArticleBySlug(context.Context, string) (articledb.Article, error)
	GetArticleByIDForUpdate(context.Context, uuid.UUID) (articledb.Article, error)
	ListArticles(context.Context, articledb.ListArticlesParams) ([]articledb.ListArticlesRow, error)
	ListArticlesPrevious(
		context.Context,
		articledb.ListArticlesPreviousParams,
	) ([]articledb.ListArticlesPreviousRow, error)
	UpdateArticle(context.Context, articledb.UpdateArticleParams) (int64, error)
}

type ArticleRepository struct{ q articleQueries }

type articleListRow struct {
	article      articledb.Article
	articleType  articledb.ArticleType
	articleLevel articledb.ArticleLevel
	section      *articledb.Section
	title        string
}

func NewArticleRepository(db articledb.DBTX) *ArticleRepository {
	return &ArticleRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.ArticleStore = (*ArticleRepository)(nil)

func (r *ArticleRepository) Create(c context.Context, a domain.Article) error {
	e := r.q.CreateArticle(
		c,
		articledb.CreateArticleParams{
			ID:                 a.ID().UUID(),
			Slug:               a.Slug().String(),
			ArticleTypeID:      a.ArticleTypeID().UUID(),
			ArticleLevelID:     a.ArticleLevelID().UUID(),
			SectionID:          sectionUUID(a.SectionID()),
			CreatedBy:          a.CreatedBy().UUID(),
			OwnerID:            a.OwnerID().UUID(),
			PublishedVersionID: versionUUID(a.PublishedVersionID()),
			DraftVersionID:     versionUUID(a.DraftVersionID()),
			SortOrder:          int32(a.SortOrder()),
			CreatedAt:          ts(a.CreatedAt()),
			UpdatedAt:          ts(a.UpdatedAt()),
			ArchivedAt:         nts(a.ArchivedAt()),
			DeletedAt:          nts(a.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.ArticleRepository.Create", e)
	}
	return nil
}

func sectionUUID(v *domain.SectionID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func versionUUID(v *domain.VersionID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func (r *ArticleRepository) ByID(c context.Context, id domain.ArticleID) (domain.Article, error) {
	v, e := r.q.GetArticleByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if e != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.ByID", e)
	}
	x, e := articleFrom(v)
	if e != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *ArticleRepository) BySlug(c context.Context, slug domain.Slug) (domain.Article, error) {
	v, err := r.q.GetArticleBySlug(c, slug.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if err != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.BySlug", err)
	}
	article, err := articleFrom(v)
	if err != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.BySlug").Because(err)
	}
	return article, nil
}

func (r *ArticleRepository) ByIDForUpdate(c context.Context, id domain.ArticleID) (domain.Article, error) {
	v, err := r.q.GetArticleByIDForUpdate(c, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Article{}, ports.ErrArticleNotFound
	}
	if err != nil {
		return domain.Article{}, pgerrors.Map("article.ArticleRepository.ByIDForUpdate", err)
	}
	article, err := articleFrom(v)
	if err != nil {
		return domain.Article{}, apperror.ErrMapping.At("article.ArticleRepository.ByIDForUpdate").Because(err)
	}
	return article, nil
}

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

func articleTypeUUID(v *domain.ArticleTypeID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func articleLevelUUID(v *domain.ArticleLevelID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func articleTypeUUIDs(values []domain.ArticleTypeID) []uuid.UUID {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		result = append(result, value.UUID())
	}
	return result
}

func articleLevelUUIDs(values []domain.ArticleLevelID) []uuid.UUID {
	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		result = append(result, value.UUID())
	}
	return result
}

func userUUID(v *domain.UserID) *uuid.UUID {
	if v == nil {
		return nil
	}
	x := v.UUID()
	return &x
}

func (r *ArticleRepository) Update(c context.Context, a domain.Article) error {
	affected, e := r.q.UpdateArticle(
		c,
		articledb.UpdateArticleParams{
			ID:                 a.ID().UUID(),
			Slug:               a.Slug().String(),
			ArticleTypeID:      a.ArticleTypeID().UUID(),
			ArticleLevelID:     a.ArticleLevelID().UUID(),
			SectionID:          sectionUUID(a.SectionID()),
			OwnerID:            a.OwnerID().UUID(),
			PublishedVersionID: versionUUID(a.PublishedVersionID()),
			DraftVersionID:     versionUUID(a.DraftVersionID()),
			SortOrder:          int32(a.SortOrder()),
			MetadataRevision:   int32(a.MetadataRevision()),
			UpdatedAt:          ts(a.UpdatedAt()),
			ArchivedAt:         nts(a.ArchivedAt()),
			DeletedAt:          nts(a.DeletedAt()),
		},
	)
	if e != nil {
		var pgErr *pgconn.PgError
		if errors.As(e, &pgErr) &&
			pgErr.Code == "23505" &&
			(pgErr.ConstraintName == "article_slug_routes_pkey" ||
				pgErr.ConstraintName == "articles_slug_active_idx") {
			return ports.ErrSlugTaken
		}
		return pgerrors.Map("article.ArticleRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrArticleNotFound
	}
	return nil
}
