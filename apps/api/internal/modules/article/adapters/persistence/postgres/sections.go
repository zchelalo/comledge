package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	articledb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/article"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

// sectionHierarchyLockKey serializes section reparenting so two concurrent
// moves cannot each pass the ancestor check and then commit a cycle.
const sectionHierarchyLockKey int64 = 0x53454354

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
	return &SectionRepository{q: articledb.New(txpostgres.NewContextDBTX(db))}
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
