package assignrole

import (
	"context"
	"encoding/json"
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

type UseCase struct {
	grants       ports.GrantStore
	users        ports.UserStore
	roles        ports.RoleStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	grants ports.GrantStore,
	users ports.UserStore,
	roles ports.RoleStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		grants:       grants,
		users:        users,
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
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.Check(
		ctx,
		actor,
		permissions.UserManage,
	); err != nil {
		return err
	}

	now := uc.clock.Now()
	metadata, err := json.Marshal(map[string]uuid.UUID{"role_id": roleID.UUID()})
	if err != nil {
		return err
	}
	entityID := userID.UUID()

	mutated := false

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, err := uc.users.ByIDForUpdateIncludingDeleted(ctx, userID); err != nil {
			return err
		}
		if _, err := uc.roles.ByIDForUpdate(ctx, roleID); err != nil {
			return err
		}
		changed, err := uc.grants.AssignRole(
			ctx,
			domain.NewUserRole(
				userID,
				roleID,
				actor,
				now,
			),
		)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutated = true
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.role_assigned",
			EntityType: "user",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to assign role",
			zap.String("stage", "assign_role"),
		)
		return err
	}
	if !mutated {
		log.Debug("assignrole unchanged", zap.String("stage", "assignrole_noop"))
	} else {
		log.Info(
			"role assigned",
			zap.String("stage", "assign_role_complete"),
			zap.String("user_id", userID.String()),
			zap.String("role_id", roleID.String()),
		)
	}
	return nil
}
