package createrole

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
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
	Key         string
	Name        string
	Description string
}

type UseCase struct {
	roles        ports.RoleStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	roles ports.RoleStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		roles:        roles,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.Role, error) {
	log := middleware.LoggerFrom(ctx)

	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.Role{}, err
	}
	if err := uc.authorizer.Check(
		ctx,
		actor,
		permissions.RoleManage,
	); err != nil {
		return domain.Role{}, err
	}
	id, err := domain.NewRoleID(uc.ids.NewUUID())
	if err != nil {
		return domain.Role{}, err
	}
	key, err := domain.NewRoleKey(cmd.Key)
	if err != nil {
		return domain.Role{}, apperror.Wrap(
			"user.CreateRole",
			apperror.InvalidArgument,
			"invalid_role_key",
			"role key must be URL-safe and cannot be new",
			err,
		)
	}
	name, err := domain.NewName(cmd.Name)
	if err != nil {
		return domain.Role{}, errInvalidRoleName.Because(err)
	}
	now := uc.clock.Now()
	role := domain.NewRole(
		id,
		key,
		name,
		cmd.Description,
		now,
	)

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if err := uc.roles.Create(ctx, role); err != nil {
			return err
		}
		entityID := id.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "role.created",
			EntityType: "role",
			EntityID:   &entityID,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to create role",
			zap.String("stage", "create_role"),
		)
		return domain.Role{}, err
	}
	log.Info(
		"role created",
		zap.String("stage", "create_role_complete"),
		zap.String("actor_id", actor.String()),
		zap.String("role_id", id.String()),
	)
	return role, nil
}
