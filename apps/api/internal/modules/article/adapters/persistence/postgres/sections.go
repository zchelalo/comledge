package postgres

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

// sectionHierarchyLockKey serializes section reparenting so two concurrent
// moves cannot each pass the ancestor check and then commit a cycle.
const sectionHierarchyLockKey int64 = 0x53454354

type sectionCursor struct {
	Direction string    `json:"d"`
	Sort      int32     `json:"s"`
	ID        uuid.UUID `json:"i"`
}

func encSection(direction string, r articledb.Section) string {
	b, _ := json.Marshal(sectionCursor{Direction: direction, Sort: r.SortOrder, ID: r.ID})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decSection(s string) (sectionCursor, error) {
	var c sectionCursor
	b, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil {
		return c, apperror.ErrInvalidCursor.Because(e)
	}
	if e = json.Unmarshal(b, &c); e != nil || c.ID == uuid.Nil() ||
		(c.Direction != "next" && c.Direction != "previous") {
		return c, apperror.ErrInvalidCursor
	}
	return c, nil
}

type sectionQueries interface {
	CreateSection(context.Context, articledb.CreateSectionParams) error
	GetSectionByID(context.Context, uuid.UUID) (articledb.Section, error)
	GetSectionBySlug(context.Context, string) (articledb.Section, error)
	GetSectionByIDForUpdate(context.Context, uuid.UUID) (articledb.Section, error)
	GetSectionPath(context.Context, uuid.UUID) ([]articledb.GetSectionPathRow, error)
	ListSections(context.Context, articledb.ListSectionsParams) ([]articledb.Section, error)
	ListSectionsPrevious(
		context.Context,
		articledb.ListSectionsPreviousParams,
	) ([]articledb.Section, error)
	ListSectionChildren(
		context.Context,
		articledb.ListSectionChildrenParams,
	) ([]articledb.ListSectionChildrenRow, error)
	ListSectionChildrenPrevious(
		context.Context,
		articledb.ListSectionChildrenPreviousParams,
	) ([]articledb.ListSectionChildrenPreviousRow, error)
	SectionAncestry(
		context.Context,
		articledb.SectionAncestryParams,
	) (articledb.SectionAncestryRow, error)
	LockSectionHierarchy(context.Context, int64) error
	UpdateSection(context.Context, articledb.UpdateSectionParams) (int64, error)
}

type SectionRepository struct{ q sectionQueries }

func NewSectionRepository(db articledb.DBTX) *SectionRepository {
	return &SectionRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.SectionStore = (*SectionRepository)(nil)

func (r *SectionRepository) Path(c context.Context, id domain.SectionID) ([]domain.Section, error) {
	rows, err := r.q.GetSectionPath(c, id.UUID())
	if err != nil {
		return nil, pgerrors.Map("article.SectionRepository.Path", err)
	}
	result := make([]domain.Section, 0, len(rows))
	for _, row := range rows {
		value, mappingErr := sectionFrom(articledb.Section{
			ID: row.ID, ParentID: row.ParentID, Name: row.Name, Slug: row.Slug,
			Description: row.Description, SortOrder: row.SortOrder, CreatedBy: row.CreatedBy,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, DeletedAt: row.DeletedAt,
		})
		if mappingErr != nil {
			return nil, apperror.ErrMapping.At("article.SectionRepository.Path").Because(mappingErr)
		}
		result = append(result, value)
	}
	return result, nil
}

func (r *SectionRepository) Create(c context.Context, s domain.Section) error {
	e := r.q.CreateSection(
		c,
		articledb.CreateSectionParams{
			ID:          s.ID().UUID(),
			ParentID:    sectionUUID(s.ParentID()),
			Name:        s.Name(),
			Slug:        s.Slug().String(),
			Description: text(s.Description()),
			SortOrder:   int32(s.SortOrder()),
			CreatedBy:   s.CreatedBy().UUID(),
			CreatedAt:   ts(s.CreatedAt()),
			UpdatedAt:   ts(s.UpdatedAt()),
			DeletedAt:   nts(s.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.SectionRepository.Create", e)
	}
	return nil
}

func (r *SectionRepository) ByID(c context.Context, id domain.SectionID) (domain.Section, error) {
	v, e := r.q.GetSectionByID(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Section{}, ports.ErrSectionNotFound
	}
	if e != nil {
		return domain.Section{}, pgerrors.Map("article.SectionRepository.ByID", e)
	}
	x, e := sectionFrom(v)
	if e != nil {
		return domain.Section{}, apperror.ErrMapping.At("article.SectionRepository.ByID").Because(e)
	}
	return x, nil
}

func (r *SectionRepository) BySlug(c context.Context, slug domain.Slug) (domain.Section, error) {
	v, e := r.q.GetSectionBySlug(c, slug.String())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Section{}, ports.ErrSectionNotFound
	}
	if e != nil {
		return domain.Section{}, pgerrors.Map("article.SectionRepository.BySlug", e)
	}
	x, e := sectionFrom(v)
	if e != nil {
		return domain.Section{}, apperror.ErrMapping.At("article.SectionRepository.BySlug").Because(e)
	}
	return x, nil
}

func (r *SectionRepository) ByIDForUpdate(c context.Context, id domain.SectionID) (domain.Section, error) {
	v, e := r.q.GetSectionByIDForUpdate(c, id.UUID())
	if errors.Is(e, pgx.ErrNoRows) {
		return domain.Section{}, ports.ErrSectionNotFound
	}
	if e != nil {
		return domain.Section{}, pgerrors.Map("article.SectionRepository.ByIDForUpdate", e)
	}
	x, e := sectionFrom(v)
	if e != nil {
		return domain.Section{}, apperror.ErrMapping.At("article.SectionRepository.ByIDForUpdate").Because(e)
	}
	return x, nil
}

func (r *SectionRepository) LockHierarchy(c context.Context) error {
	if e := r.q.LockSectionHierarchy(c, sectionHierarchyLockKey); e != nil {
		return pgerrors.Map("article.SectionRepository.LockHierarchy", e)
	}
	return nil
}

func (r *SectionRepository) HasAncestor(
	c context.Context,
	sectionID domain.SectionID,
	ancestorID domain.SectionID,
) (bool, error) {
	row, e := r.q.SectionAncestry(
		c,
		articledb.SectionAncestryParams{
			AncestorID: ancestorID.UUID(),
			SectionID:  sectionID.UUID(),
		},
	)
	if e != nil {
		return false, pgerrors.Map("article.SectionRepository.HasAncestor", e)
	}
	if row.HasAncestor || row.Looped {
		return true, nil
	}
	if row.Broken {
		return false, ports.ErrSectionNotFound
	}
	return false, nil
}

func (r *SectionRepository) List(
	c context.Context,
	search, cursor string,
	limit int32,
) ([]domain.Section, string, string, error) {
	if limit <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}
	var decoded sectionCursor
	if cursor != "" {
		var e error
		decoded, e = decSection(cursor)
		if e != nil {
			return nil, "", "", e
		}
	}
	var rows []articledb.Section
	var e error
	if decoded.Direction == "previous" {
		rows, e = r.q.ListSectionsPrevious(
			c,
			articledb.ListSectionsPreviousParams{
				CursorSortOrder: decoded.Sort,
				CursorID:        decoded.ID,
				Search:          searchText(search),
				LimitCount:      limit + 1,
			},
		)
	} else {
		var id *uuid.UUID
		var sort pgtype.Int4
		if decoded.Direction == "next" {
			id = &decoded.ID
			sort = pgtype.Int4{Int32: decoded.Sort, Valid: true}
		}
		rows, e = r.q.ListSections(
			c,
			articledb.ListSectionsParams{
				CursorSortOrder: sort,
				CursorID:        id,
				Search:          searchText(search),
				LimitCount:      limit + 1,
			},
		)
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("article.SectionRepository.List", e)
	}
	more := len(rows) > int(limit)
	if more {
		rows = rows[:limit]
	}
	if decoded.Direction == "previous" {
		reverseSections(rows)
	}
	next, prev := sectionCursors(rows, decoded.Direction, more)
	out := make([]domain.Section, 0, len(rows))
	for _, row := range rows {
		x, e := sectionFrom(row)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("article.SectionRepository.List").Because(e)
		}
		out = append(out, x)
	}
	return out, next, prev, nil
}

func (r *SectionRepository) ListChildren(
	c context.Context,
	p *domain.SectionID,
	search, cursor string,
	limit int32,
) ([]domain.Section, []bool, string, string, error) {
	if limit <= 0 {
		return nil, nil, "", "", apperror.ErrInvalidLimit
	}
	direction := ""
	var decoded sectionCursor
	if cursor != "" {
		var e error
		decoded, e = decSection(cursor)
		if e != nil {
			return nil, nil, "", "", e
		}
	}
	direction = decoded.Direction
	var v []articledb.Section
	var hasChildren []bool
	var e error
	if direction == "previous" {
		rows, queryErr := r.q.ListSectionChildrenPrevious(
			c,
			articledb.ListSectionChildrenPreviousParams{
				ParentID:        sectionUUID(p),
				CursorSortOrder: decoded.Sort,
				CursorID:        decoded.ID,
				Search:          searchText(search),
				LimitCount:      limit + 1,
			},
		)
		e = queryErr
		for _, row := range rows {
			v = append(v, sectionRecordFromPreviousRow(row))
			hasChildren = append(hasChildren, row.HasChildren)
		}
	} else {
		var id *uuid.UUID
		var sort pgtype.Int4
		if direction == "next" {
			id = &decoded.ID
			sort = pgtype.Int4{Int32: decoded.Sort, Valid: true}
		}
		rows, queryErr := r.q.ListSectionChildren(
			c,
			articledb.ListSectionChildrenParams{
				ParentID:        sectionUUID(p),
				CursorSortOrder: sort,
				CursorID:        id,
				Search:          searchText(search),
				LimitCount:      limit + 1,
			},
		)
		e = queryErr
		for _, row := range rows {
			v = append(v, sectionRecordFromRow(row))
			hasChildren = append(hasChildren, row.HasChildren)
		}
	}
	if e != nil {
		return nil, nil, "", "", pgerrors.Map("article.SectionRepository.ListChildren", e)
	}
	more := len(v) > int(limit)
	if more {
		v = v[:limit]
		hasChildren = hasChildren[:limit]
	}
	if direction == "previous" {
		reverseSections(v)
		reverseBools(hasChildren)
	}
	next, prev := sectionCursors(v, direction, more)
	out := make([]domain.Section, 0, len(v))
	for _, row := range v {
		x, e := sectionFrom(row)
		if e != nil {
			return nil, nil, "", "", apperror.ErrMapping.At("article.SectionRepository.ListChildren").Because(e)
		}
		out = append(out, x)
	}
	return out, hasChildren, next, prev, nil
}

func sectionRecordFromRow(row articledb.ListSectionChildrenRow) articledb.Section {
	return articledb.Section{
		ID:          row.ID,
		ParentID:    row.ParentID,
		Name:        row.Name,
		Slug:        row.Slug,
		Description: row.Description,
		SortOrder:   row.SortOrder,
		CreatedBy:   row.CreatedBy,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
	}
}

func sectionRecordFromPreviousRow(row articledb.ListSectionChildrenPreviousRow) articledb.Section {
	return articledb.Section{
		ID:          row.ID,
		ParentID:    row.ParentID,
		Name:        row.Name,
		Slug:        row.Slug,
		Description: row.Description,
		SortOrder:   row.SortOrder,
		CreatedBy:   row.CreatedBy,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		DeletedAt:   row.DeletedAt,
	}
}

func sectionCursors(rows []articledb.Section, direction string, more bool) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	next, prev := "", ""
	if direction == "next" {
		prev = encSection("previous", rows[0])
		if more {
			next = encSection("next", rows[len(rows)-1])
		}
	} else if direction == "previous" {
		next = encSection("next", rows[len(rows)-1])
		if more {
			prev = encSection("previous", rows[0])
		}
	} else if more {
		next = encSection("next", rows[len(rows)-1])
	}
	return next, prev
}

func reverseSections(rows []articledb.Section) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}

func reverseBools(values []bool) {
	for left, right := 0, len(values)-1; left < right; left, right = left+1, right-1 {
		values[left], values[right] = values[right], values[left]
	}
}

func (r *SectionRepository) Update(c context.Context, s domain.Section) error {
	affected, e := r.q.UpdateSection(
		c,
		articledb.UpdateSectionParams{
			ID:          s.ID().UUID(),
			ParentID:    sectionUUID(s.ParentID()),
			Name:        s.Name(),
			Slug:        s.Slug().String(),
			Description: text(s.Description()),
			SortOrder:   int32(s.SortOrder()),
			UpdatedAt:   ts(s.UpdatedAt()),
			DeletedAt:   nts(s.DeletedAt()),
		},
	)
	if e != nil {
		return pgerrors.Map("article.SectionRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrSectionNotFound
	}
	return nil
}
