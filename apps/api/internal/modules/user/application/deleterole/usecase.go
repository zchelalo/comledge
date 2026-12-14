package deleterole

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID uuid.UUID
	RoleID  uuid.UUID
}

type UseCase struct {
	roles        ports.RoleStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	roles ports.RoleStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		roles:        roles,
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
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.Check(ctx, actor, permissions.RoleManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		role, err := uc.roles.ByIDForUpdate(ctx, roleID)
		if err != nil {
			return err
		}
		if role.DeletedAt() != nil {
			return nil
		}
		mutated = true
		role.SoftDelete(now)
		if err := uc.roles.Update(ctx, role); err != nil {
			return err
		}
		entityID := roleID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "role.deleted",
			EntityType: "role",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to delete role",
			zap.String("stage", "delete_role"),
			zap.String("role_id", roleID.String()),
		)
		return err
	}
	if !mutated {
		log.Debug(
			"role deletion was a no-op",
			zap.String("stage", "delete_role_noop"),
			zap.String("actor_id", actor.String()),
			zap.String("role_id", roleID.String()),
		)
		return nil
	}
	log.Info(
		"role deleted",
		zap.String("stage", "delete_role_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("role_id", roleID.String()),
	)
	return nil
}
