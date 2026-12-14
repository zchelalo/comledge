package postgres

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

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
