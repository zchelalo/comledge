package listdirectoryusers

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
	Users      []ports.DirectoryUser
	NextCursor string
	PrevCursor string
}

type Store interface {
	Users(
		ctx context.Context,
		search, cursor string,
		limit int32,
	) (ports.DirectoryPage[ports.DirectoryUser], error)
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
			"failed to list article ACL users",
			zap.String("stage", "list_directory_users"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"article ACL users listed",
		zap.String("stage", "list_directory_users_complete"),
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
	page, err := uc.directory.Users(ctx, cmd.Search, cmd.Cursor, cmd.Limit)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Users:      page.Items,
		NextCursor: page.NextCursor,
		PrevCursor: page.PrevCursor,
	}, nil
}
