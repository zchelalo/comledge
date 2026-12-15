package get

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

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.User, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.User{}, err
	}
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return domain.User{}, err
	}
	if actor != target {
		if err := uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
			return domain.User{}, err
		}
		user, err := uc.users.ByIDIncludingDeleted(ctx, target)
		if err != nil {
			middleware.LogFailure(
				log,
				err,
				"failed to load user",
				zap.String("stage", "load_user"),
				zap.String("user_id", target.String()),
			)
		}
		return user, err
	}
	user, err := uc.users.ByID(ctx, target)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to load user",
			zap.String("stage", "load_user"),
			zap.String("user_id", target.String()),
		)
		return domain.User{}, err
	}
	return user, nil
}
