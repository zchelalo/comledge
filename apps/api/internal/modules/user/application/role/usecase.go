package role

import (
	"context"
	"encoding/json"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	roles        ports.RoleStore
	authorizer   *authorize.Checker
	ids          idgen.Generator
	clock        clock.Clock
	audit        ports.AuditAppender
	transactions tx.Manager
}

func New(roles ports.RoleStore, authorizer *authorize.Checker, ids idgen.Generator, clock clock.Clock, audit ports.AuditAppender, transactions tx.Manager) *UseCase {
	return &UseCase{roles: roles, authorizer: authorizer, ids: ids, clock: clock, audit: audit, transactions: transactions}
}

func (uc *UseCase) Create(ctx context.Context, cmd CreateCommand) (domain.Role, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Role{}, err
	}
	if err = uc.authorizer.Check(ctx, actor, "role.manage"); err != nil {
		return domain.Role{}, err
	}
	id, err := domain.NewRoleID(uc.ids.NewUUID())
	if err != nil {
		return domain.Role{}, err
	}
	key, err := domain.NewKey(cmd.Key)
	if err != nil {
		return domain.Role{}, err
	}
	name, err := domain.NewName(cmd.Name)
	if err != nil {
		return domain.Role{}, err
	}
	role := domain.NewRole(id, key, name, cmd.Description, uc.clock.Now())
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.roles.Create(ctx, role); err != nil {
			return err
		}
		id := role.ID().UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor.UUID(), Action: "role.created", EntityType: "role", EntityID: &id, CreatedAt: role.CreatedAt()})
	})
	if err != nil {
		return domain.Role{}, err
	}
	return role, nil
}

func (uc *UseCase) Update(ctx context.Context, cmd UpdateCommand) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.Check(ctx, actor, "role.manage"); err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	key, err := domain.NewKey(cmd.Key)
	if err != nil {
		return err
	}
	name, err := domain.NewName(cmd.Name)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		role, err := uc.roles.ByIDForUpdate(ctx, roleID)
		if err != nil {
			return err
		}
		before, _ := json.Marshal(map[string]string{"key": role.Key().String(), "name": role.Name().String(), "description": role.Description()})
		role.Change(key, name, cmd.Description, now)
		if err := uc.roles.Update(ctx, role); err != nil {
			return err
		}
		id := role.ID().UUID()
		metadata, _ := json.Marshal(map[string]json.RawMessage{"before": before})
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor.UUID(), Action: "role.updated", EntityType: "role", EntityID: &id, Metadata: metadata, CreatedAt: now})
	})
}

func (uc *UseCase) Delete(ctx context.Context, cmd DeleteCommand) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		role, err := uc.roles.ByIDForUpdate(ctx, roleID)
		if err != nil {
			return err
		}
		if role.DeletedAt() != nil {
			return nil
		}
		role.SoftDelete(now)
		if err := uc.roles.Update(ctx, role); err != nil {
			return err
		}
		id := role.ID().UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor.UUID(), Action: "role.deleted", EntityType: "role", EntityID: &id, CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to delete role", zap.String("stage", "delete_role"), zap.String("role_id", roleID.String()), zap.Error(err))
	}
	return err
}
