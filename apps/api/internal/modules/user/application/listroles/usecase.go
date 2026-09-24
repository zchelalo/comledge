package listroles

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	roles      ports.RoleStore
	authorizer *authorize.Checker
}

func New(
	roles ports.RoleStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		roles:      roles,
		authorizer: authorizer,
	}
}

type Result struct {
	Roles      []domain.Role
	NextCursor string
	PrevCursor string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid role actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}
	if err = uc.authorizer.CheckAny(
		ctx,
		actor,
		permissions.UserManage,
		permissions.RoleManage,
		permissions.ArticleTypeManage,
		permissions.ArticleLevelManage,
	); err != nil {
		log.Warn(
			"role listing denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", actor.String()),
		)
		return Result{}, err
	}
	roles, next, prev, err := uc.roles.List(ctx, cmd.Search, cmd.Cursor, cmd.Limit)
	if err != nil {
		log.Error(
			"failed to list roles",
			zap.String("stage", "list_roles"),
			zap.Error(err),
		)
		return Result{}, err
	}
	return Result{Roles: roles, NextCursor: next, PrevCursor: prev}, nil
}
