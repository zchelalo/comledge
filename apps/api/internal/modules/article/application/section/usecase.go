package section

import (
	"context"
	"encoding/json"
	"errors"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	sections   ports.SectionStore
	authorizer *authorize.Checker
	audit      ports.AuditAppender
	tx         tx.Manager
	ids        idgen.Generator
	clock      clock.Clock
}

type sectionSnapshot struct {
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description string     `json:"description"`
	SortOrder   int        `json:"sort_order"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

func snapshotSection(value domain.Section) sectionSnapshot {
	var parentID *uuid.UUID
	if value.ParentID() != nil {
		id := value.ParentID().UUID()
		parentID = &id
	}
	return sectionSnapshot{Name: value.Name(), Slug: value.Slug().String(), Description: value.Description(), SortOrder: value.SortOrder(), ParentID: parentID}
}

func New(sections ports.SectionStore, authorizer *authorize.Checker, audit ports.AuditAppender, transactions tx.Manager, ids idgen.Generator, clock clock.Clock) *UseCase {
	return &UseCase{sections: sections, authorizer: authorizer, audit: audit, tx: transactions, ids: ids, clock: clock}
}

func (uc *UseCase) Create(ctx context.Context, cmd Command) (domain.Section, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Section{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return domain.Section{}, err
	}
	id, err := domain.NewSectionID(uc.ids.NewUUID())
	if err != nil {
		return domain.Section{}, err
	}
	slug, err := domain.NewSlug(cmd.Slug)
	if err != nil {
		return domain.Section{}, err
	}
	var parent *domain.SectionID
	if cmd.ParentID != nil {
		value, err := domain.NewSectionID(*cmd.ParentID)
		if err != nil {
			return domain.Section{}, err
		}
		if value.UUID() == id.UUID() {
			return domain.Section{}, ports.ErrSectionSelfParent
		}
		parent = &value
	}
	now := uc.clock.Now()
	value := domain.NewSection(id, parent, cmd.Name, slug, cmd.Description, cmd.SortOrder, actor, now)
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		if parent != nil {
			if _, err := uc.sections.ByIDForUpdate(ctx, *parent); err != nil {
				return err
			}
		}
		if err := uc.sections.Create(ctx, value); err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "section.created", EntityType: "section", EntityID: ptr(id.UUID()), CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to create section", zap.String("stage", "create_section"), zap.String("section_id", id.String()), zap.Error(err))
		return domain.Section{}, err
	}
	log.Info("section created", zap.String("stage", "create_section_complete"), zap.String("actor_id", actor.String()), zap.String("section_id", id.String()))
	return value, err
}

func (uc *UseCase) Get(ctx context.Context, actorID, sectionID uuid.UUID) (domain.Section, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(actorID)
	if err != nil {
		return domain.Section{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return domain.Section{}, err
	}
	id, err := domain.NewSectionID(sectionID)
	if err != nil {
		return domain.Section{}, err
	}
	value, err := uc.sections.ByID(ctx, id)
	if err != nil {
		if errors.Is(err, ports.ErrSectionNotFound) {
			log.Warn("section not found", zap.String("stage", "load_section"), zap.String("section_id", id.String()))
		} else {
			log.Error("failed to load section", zap.String("stage", "load_section"), zap.String("section_id", id.String()), zap.Error(err))
		}
	}
	return value, err
}

func (uc *UseCase) List(ctx context.Context, cmd ListCommand) ([]domain.Section, string, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return nil, "", err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return nil, "", err
	}
	var parent *domain.SectionID
	if cmd.ParentID != nil {
		value, err := domain.NewSectionID(*cmd.ParentID)
		if err != nil {
			return nil, "", err
		}
		parent = &value
	}
	return uc.sections.ListChildren(ctx, parent, cmd.Search, cmd.Cursor, cmd.Limit)
}

func (uc *UseCase) Update(ctx context.Context, cmd Command) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	id, err := domain.NewSectionID(cmd.SectionID)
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
		if value == id {
			return ports.ErrSectionSelfParent
		}
		parent = &value
	}
	now := uc.clock.Now()
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		value, err := uc.lockSectionAndParent(ctx, id, parent)
		if err != nil {
			return err
		}
		if parent != nil {
			cycle, err := uc.hasCycle(ctx, id, *parent)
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
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "section.updated", EntityType: "section", EntityID: ptr(id.UUID()), Metadata: metadata, CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to update section", zap.String("stage", "update_section"), zap.String("section_id", id.String()), zap.Error(err))
	}
	return err
}

func (uc *UseCase) lockSectionAndParent(ctx context.Context, sectionID domain.SectionID, parentID *domain.SectionID) (domain.Section, error) {
	if parentID == nil {
		return uc.sections.ByIDForUpdate(ctx, sectionID)
	}
	if sectionID.String() < parentID.String() {
		section, err := uc.sections.ByIDForUpdate(ctx, sectionID)
		if err != nil {
			return domain.Section{}, err
		}
		if _, err := uc.sections.ByIDForUpdate(ctx, *parentID); err != nil {
			return domain.Section{}, err
		}
		return section, nil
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

func (uc *UseCase) Delete(ctx context.Context, cmd DeleteCommand) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	id, err := domain.NewSectionID(cmd.SectionID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.SectionManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		value, err := uc.sections.ByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		value.SoftDelete(now)
		if err := uc.sections.Update(ctx, value); err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "section.deleted", EntityType: "section", EntityID: ptr(id.UUID()), CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to delete section", zap.String("stage", "delete_section"), zap.String("section_id", id.String()), zap.Error(err))
		return err
	}
	log.Info("section deleted", zap.String("stage", "delete_section_complete"), zap.String("actor_id", actor.String()), zap.String("section_id", id.String()))
	return nil
}

func ptr(value uuid.UUID) *uuid.UUID { return &value }
