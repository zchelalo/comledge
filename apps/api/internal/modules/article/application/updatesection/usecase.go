package updatesection

import (
	"context"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID     uuid.UUID
	SectionID   uuid.UUID
	ParentID    *uuid.UUID
	Name        string
	Slug        string
	Description string
	SortOrder   int
}

type snapshot struct {
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description string     `json:"description"`
	SortOrder   int        `json:"sort_order"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

type UseCase struct {
	sections     ports.SectionStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	sections ports.SectionStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		sections:     sections,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	sectionID, err := domain.NewSectionID(cmd.SectionID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return err
	}
	slug, err := domain.NewSlug(cmd.Slug)
	if err != nil {
		return err
	}
	var parent *domain.SectionID
	if cmd.ParentID != nil {
		value, err := domain.NewSectionID(*cmd.ParentID)
		if err != nil {
			return err
		}
		if value == sectionID {
			return ports.ErrSectionSelfParent
		}
		parent = &value
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		value, err := uc.lockSectionAndParent(ctx, sectionID, parent)
		if err != nil {
			return err
		}
		if parent != nil {
			cycle, err := uc.hasCycle(ctx, sectionID, *parent)
			if err != nil {
				return err
			}
			if cycle {
				return ports.ErrSectionCycle
			}
		}
		before, err := json.Marshal(snapshotSection(value))
		if err != nil {
			return err
		}
		value.Change(parent, cmd.Name, slug, cmd.Description, cmd.SortOrder, now)
		if err := uc.sections.Update(ctx, value); err != nil {
			return err
		}
		after, err := json.Marshal(snapshotSection(value))
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		entityID := sectionID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor,
			Action:     "section.updated",
			EntityType: "section",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		log.Error(
			"failed to update section",
			zap.String("stage", "update_section"),
			zap.String("section_id", sectionID.String()),
			zap.Error(err),
		)
		return err
	}
	log.Info(
		"section updated",
		zap.String("stage", "update_section_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("section_id", sectionID.String()),
	)
	return nil
}

func snapshotSection(value domain.Section) snapshot {
	var parentID *uuid.UUID
	if value.ParentID() != nil {
		id := value.ParentID().UUID()
		parentID = &id
	}
	return snapshot{
		Name:        value.Name(),
		Slug:        value.Slug().String(),
		Description: value.Description(),
		SortOrder:   value.SortOrder(),
		ParentID:    parentID,
	}
}

func (uc *UseCase) lockSectionAndParent(
	ctx context.Context,
	sectionID domain.SectionID,
	parentID *domain.SectionID,
) (domain.Section, error) {
	if parentID == nil {
		return uc.sections.ByIDForUpdate(ctx, sectionID)
	}
	if sectionID.String() < parentID.String() {
		value, err := uc.sections.ByIDForUpdate(ctx, sectionID)
		if err != nil {
			return domain.Section{}, err
		}
		if _, err := uc.sections.ByIDForUpdate(ctx, *parentID); err != nil {
			return domain.Section{}, err
		}
		return value, nil
	}
	if _, err := uc.sections.ByIDForUpdate(ctx, *parentID); err != nil {
		return domain.Section{}, err
	}
	return uc.sections.ByIDForUpdate(ctx, sectionID)
}

func (uc *UseCase) hasCycle(ctx context.Context, sectionID, parentID domain.SectionID) (bool, error) {
	current := parentID
	for range 1000 {
		if current == sectionID {
			return true, nil
		}
		parent, err := uc.sections.ByID(ctx, current)
		if err != nil {
			return false, err
		}
		if parent.ParentID() == nil {
			return false, nil
		}
		current = *parent.ParentID()
	}
	return true, nil
}
