package list

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrInvalidStatus = apperror.New(
	apperror.InvalidArgument,
	"invalid_user_status",
	"status must be active or inactive",
)

type UseCase struct {
	users      ports.UserStore
	authorizer *authorize.Checker
}

func New(
	users ports.UserStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		users:      users,
		authorizer: authorizer,
	}
}

type Result struct {
	Users      []domain.User
	NextCursor string
	PrevCursor string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		log.Warn("invalid user actor", zap.String("stage", "validate_input"))
		return Result{}, err
	}
	if err = uc.authorizer.CheckAny(
		ctx,
		actor,
		permissions.UserManage,
		permissions.ArticleTypeManage,
		permissions.ArticleLevelManage,
	); err != nil {
		log.Warn(
			"user listing denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", actor.String()),
		)
		return Result{}, err
	}
	status := cmd.Status
	if status == "" {
		status = "active"
	}
	if status != "active" && status != "inactive" {
		return Result{}, ErrInvalidStatus
	}
	if status == "inactive" {
		if err = uc.authorizer.Check(
			ctx,
			actor,
			permissions.UserManage,
		); err != nil {
			return Result{}, err
		}
	}
	users, next, prev, err := uc.users.List(
		ctx,
		cmd.Search,
		cmd.Cursor,
		status,
		cmd.Limit,
	)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list users",
			zap.String("stage", "list_users"),
		)
		return Result{}, err
	}
	return Result{
		Users:      users,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}
