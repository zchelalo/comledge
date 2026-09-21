package listselfcapabilities

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type UseCase struct {
	authorizer *authorize.Checker
}

func New(authorizer *authorize.Checker) *UseCase {
	return &UseCase{authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) ([]string, error) {
	actorID, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return nil, err
	}
	return uc.authorizer.Capabilities(ctx, actorID, permissions.GlobalKeys())
}
