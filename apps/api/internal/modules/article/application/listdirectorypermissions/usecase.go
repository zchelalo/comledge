package listdirectorypermissions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/directoryauth"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"go.uber.org/zap"
)

type Command struct {
	ActorID   uuid.UUID
	ArticleID uuid.UUID
	Search    string
	Cursor    string
	Limit     int32
}

type Result struct {
	Permissions []ports.DirectoryPermission
	NextCursor  string
	PrevCursor  string
}

type Store interface {
	Permissions(
		ctx context.Context,
		search, cursor string,
		limit int32,
	) (ports.DirectoryPage[ports.DirectoryPermission], error)
}

type UseCase struct {
	articles   ports.ArticleStore
	catalog    ports.CatalogStore
	directory  Store
	authorizer *authorize.Checker
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	directory Store,
	authorizer *authorize.Checker,
) *UseCase {
	return &UseCase{
		articles:   articles,
		catalog:    catalog,
		directory:  directory,
		authorizer: authorizer,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	result, err := uc.execute(ctx, cmd)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list article ACL permissions",
			zap.String("stage", "list_directory_permissions"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"article ACL permissions listed",
		zap.String("stage", "list_directory_permissions_complete"),
		zap.String("actor_id", cmd.ActorID.String()),
	)
	return result, nil
}

func (uc *UseCase) execute(ctx context.Context, cmd Command) (Result, error) {
	if _, err := directoryauth.Authorize(
		ctx,
		uc.articles,
		uc.catalog,
		uc.authorizer,
		cmd.ActorID,
		cmd.ArticleID,
	); err != nil {
		return Result{}, err
	}
	page, err := uc.directory.Permissions(
		ctx,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Permissions: page.Items,
		NextCursor:  page.NextCursor,
		PrevCursor:  page.PrevCursor,
	}, nil
}
