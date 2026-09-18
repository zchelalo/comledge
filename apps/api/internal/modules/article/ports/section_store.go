package ports

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

type SectionStore interface {
	Create(ctx context.Context, section domain.Section) error
	ByID(ctx context.Context, id domain.SectionID) (domain.Section, error)
	ByIDForUpdate(ctx context.Context, id domain.SectionID) (domain.Section, error)
	ListChildren(
		ctx context.Context,
		parentID *domain.SectionID,
		search, cursor string,
		limit int32,
	) ([]domain.Section, string, string, error)
	Update(ctx context.Context, section domain.Section) error
}
