package postgres

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"uuid"
)

type sectionCursor struct {
	Sort int32     `json:"s"`
	ID   uuid.UUID `json:"i"`
}

func encSection(r articledb.Section) string {
	b, _ := json.Marshal(sectionCursor{r.SortOrder, r.ID})
	return base64.RawURLEncoding.EncodeToString(b)
}
func decSection(s string) (sectionCursor, error) {
	var c sectionCursor
	b, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(b, &c); e != nil || c.ID == uuid.Nil() {
		return c, apperror.ErrInvalidCursor
	}
	return c, nil
}

type sectionQueries interface {
	CreateSection(context.Context, articledb.CreateSectionParams) error
	GetSectionByID(context.Context, uuid.UUID) (articledb.Section, error)
	GetSectionByIDForUpdate(context.Context, uuid.UUID) (articledb.Section, error)
	ListSectionChildren(context.Context, articledb.ListSectionChildrenParams) ([]articledb.Section, error)
	UpdateSection(context.Context, articledb.UpdateSectionParams) (int64, error)
}
type SectionRepository struct{ q sectionQueries }

func NewSectionRepository(db articledb.DBTX) *SectionRepository {
	return &SectionRepository{q: articledb.New(tx.NewContextDBTX(db))}
}

var _ ports.SectionStore = (*SectionRepository)(nil)

func (r *SectionRepository) Create(c context.Context, s domain.Section) error {
	e := r.q.CreateSection(c, articledb.CreateSectionParams{ID: s.ID().UUID(), ParentID: sectionUUID(s.ParentID()), Name: s.Name(), Slug: s.Slug().String(), Description: text(s.Description()), SortOrder: int32(s.SortOrder()), CreatedBy: s.CreatedBy().UUID(), CreatedAt: ts(s.CreatedAt()), UpdatedAt: ts(s.UpdatedAt()), DeletedAt: nts(s.DeletedAt())})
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

func (r *SectionRepository) ListChildren(c context.Context, p *domain.SectionID, search, cursor string, limit int32) ([]domain.Section, string, error) {
	if limit <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var id *uuid.UUID
	var sort pgtype.Int4
	if cursor != "" {
		v, e := decSection(cursor)
		if e != nil {
			return nil, "", e
		}
		id = &v.ID
		sort = pgtype.Int4{Int32: v.Sort, Valid: true}
	}
	v, e := r.q.ListSectionChildren(c, articledb.ListSectionChildrenParams{ParentID: sectionUUID(p), CursorSortOrder: sort, CursorID: id, Search: searchText(search), LimitCount: limit + 1})
	if e != nil {
		return nil, "", pgerrors.Map("article.SectionRepository.ListChildren", e)
	}
	next := ""
	if len(v) > int(limit) {
		v = v[:limit]
		next = encSection(v[len(v)-1])
	}
	out := make([]domain.Section, 0, len(v))
	for _, row := range v {
		x, e := sectionFrom(row)
		if e != nil {
			return nil, "", apperror.ErrMapping.At("article.SectionRepository.ListChildren").Because(e)
		}
		out = append(out, x)
	}
	return out, next, nil
}
func (r *SectionRepository) Update(c context.Context, s domain.Section) error {
	affected, e := r.q.UpdateSection(c, articledb.UpdateSectionParams{ID: s.ID().UUID(), ParentID: sectionUUID(s.ParentID()), Name: s.Name(), Slug: s.Slug().String(), Description: text(s.Description()), SortOrder: int32(s.SortOrder()), UpdatedAt: ts(s.UpdatedAt()), DeletedAt: nts(s.DeletedAt())})
	if e != nil {
		return pgerrors.Map("article.SectionRepository.Update", e)
	}
	if affected == 0 {
		return ports.ErrSectionNotFound
	}
	return nil
}
