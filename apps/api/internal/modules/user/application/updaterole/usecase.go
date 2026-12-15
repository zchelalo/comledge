package updaterole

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
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var errInvalidRoleName = apperror.New(
	apperror.InvalidArgument,
	"invalid_role_name",
	"role name is required",
)

type Command struct {
	ActorID     uuid.UUID
	RoleID      uuid.UUID
	Key         string
	Name        string
	Description string
}

type snapshot struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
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
	key, err := domain.NewRoleKey(cmd.Key)
	if err != nil {
		return apperror.Wrap(
			"user.UpdateRole",
			apperror.InvalidArgument,
			"invalid_role_key",
			"role key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.NewName(cmd.Name)
	if err != nil {
		return errInvalidRoleName.Because(err)
	}
	if err := uc.authorizer.Check(
		ctx,
		actor,
		permissions.RoleManage,
	); err != nil {
		return err
	}
	now := uc.clock.Now()

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		role, err := uc.roles.ByIDForUpdate(ctx, roleID)
		if err != nil {
			return err
		}
		before, err := json.Marshal(
			snapshot{
				Key:         role.Key().String(),
				Name:        role.Name().String(),
				Description: role.Description(),
			},
		)
		if err != nil {
			return err
		}
		role.Change(
			key,
			name,
			cmd.Description,
			now,
		)
		if err := uc.roles.Update(ctx, role); err != nil {
			return err
		}
		after, err := json.Marshal(
			snapshot{
				Key:         role.Key().String(),
				Name:        role.Name().String(),
				Description: role.Description(),
			},
		)
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		entityID := roleID.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "role.updated",
			EntityType: "role",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to update role",
			zap.String("stage", "update_role"),
			zap.String("role_id", roleID.String()),
		)
		return err
	}
	log.Info(
		"role updated",
		zap.String("stage", "update_role_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("role_id", roleID.String()),
	)
	return nil
}
