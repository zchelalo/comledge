package listsections

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID  uuid.UUID
	ParentID *uuid.UUID
	Search   string
	Cursor   string
	Limit    int32
}

type UseCase struct {
	sections   ports.SectionStore
	authorizer *authorize.Checker
}

type Result struct {
	Sections    []domain.Section
	HasChildren []bool
	NextCursor  string
	PrevCursor  string
}

func New(
	sections ports.SectionStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		sections:   sections,
		authorizer: authorizer,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return Result{}, err
	}

	parentID, err := sectionID(cmd.ParentID)
	if err != nil {
		return Result{}, err
	}

	sections, hasChildren, next, prev, err := uc.sections.ListChildren(
		ctx,
		parentID,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		log.Error(
			"failed to list sections",
			zap.String("stage", "list_sections"),
			zap.Error(err),
		)
		return Result{}, err
	}

	return Result{
		Sections:    sections,
		HasChildren: hasChildren,
		NextCursor:  next,
		PrevCursor:  prev,
	}, nil
}

func sectionID(value *uuid.UUID) (*domain.SectionID, error) {
	if value == nil {
		return nil, nil
	}
	id, err := domain.NewSectionID(*value)
	if err != nil {
		return nil, err
	}
	return &id, nil
}
