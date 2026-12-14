package listsectionoptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type Command struct {
	ActorID uuid.UUID
	Search  string
	Cursor  string
	Limit   int32
}

type Result struct {
	Sections   []domain.Section
	NextCursor string
	PrevCursor string
}

type UseCase struct {
	sections ports.SectionStore
}

func New(sections ports.SectionStore) *UseCase {
	return &UseCase{sections: sections}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	if _, err := domain.NewUserID(cmd.ActorID); err != nil {
		return Result{}, err
	}
	items, next, prev, err := uc.sections.List(
		ctx,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Sections:   items,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}
