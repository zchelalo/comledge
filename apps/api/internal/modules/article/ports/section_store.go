package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type SectionStore interface {
	Create(ctx context.Context, section domain.Section) error
	ByID(ctx context.Context, id domain.SectionID) (domain.Section, error)
	BySlug(ctx context.Context, slug domain.Slug) (domain.Section, error)
	ByIDForUpdate(ctx context.Context, id domain.SectionID) (domain.Section, error)
	List(
		ctx context.Context,
		search, cursor string,
		limit int32,
	) ([]domain.Section, string, string, error)
	ListChildren(
		ctx context.Context,
		parentID *domain.SectionID,
		search, cursor string,
		limit int32,
	) ([]domain.Section, []bool, string, string, error)
	HasAncestor(
		ctx context.Context,
		sectionID domain.SectionID,
		ancestorID domain.SectionID,
	) (bool, error)
	LockHierarchy(ctx context.Context) error
	Update(ctx context.Context, section domain.Section) error
}

type SectionPathStore interface {
	Path(ctx context.Context, id domain.SectionID) ([]domain.Section, error)
}
