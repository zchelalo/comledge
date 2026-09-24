package listpermissions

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

type UseCase struct {
	permissions ports.PermissionStore
	authorizer  *authorize.Checker
}

func New(
	permissionStore ports.PermissionStore,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		permissions: permissionStore,
		authorizer:  authorizer,
	}
}

type Result struct {
	Permissions []domain.Permission
	NextCursor  string
	PrevCursor  string
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if err := uc.authorizer.CheckAny(
		ctx,
		actor,
		permissions.UserManage,
		permissions.RoleManage,
		permissions.ArticleTypeManage,
		permissions.ArticleLevelManage,
	); err != nil {
		return Result{}, err
	}
	items, next, prev, err := uc.permissions.List(ctx, cmd.Search, cmd.Cursor, cmd.Limit)
	if err != nil {
		log.Error(
			"failed to list permissions",
			zap.String("stage", "list_permissions"),
			zap.Error(err),
		)
		return Result{}, err
	}
	for _, permission := range items {
		if !permissions.Known(permission.Key().String()) {
			return Result{}, apperror.ErrMapping.At("user.listpermissions.unknown_key")
		}
	}
	return Result{Permissions: items, NextCursor: next, PrevCursor: prev}, nil
}
