package listcreatetypeoptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type Command struct {
	ActorID uuid.UUID
	Search  string
	Cursor  string
	Limit   int32
}

type Result struct {
	Types      []domain.ArticleType
	NextCursor string
	PrevCursor string
}

type Authorizer interface {
	ScopeRules(ctx context.Context, userID domain.UserID) (ports.AuthorizationActor, error)
	AllowsTypeLevel(
		actor ports.AuthorizationActor,
		typeID domain.ArticleTypeID,
		levelID domain.ArticleLevelID,
		permission string,
	) bool
}

type UseCase struct {
	stores     ports.CreateOptionsStore
	authorizer Authorizer
}

func New(stores ports.CreateOptionsStore, authorizer Authorizer) *UseCase {
	return &UseCase{stores: stores, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	log := middleware.LoggerFrom(ctx)
	result, err := uc.execute(ctx, cmd)
	if err != nil {
		middleware.LogFailure(
			log,
			err,
			"failed to list creatable article types",
			zap.String("stage", "list_creatable_types"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"creatable article types listed",
		zap.String("stage", "list_creatable_types_complete"),
		zap.String("actor_id", cmd.ActorID.String()),
	)
	return result, nil
}

func (uc *UseCase) execute(ctx context.Context, cmd Command) (Result, error) {
	userID, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	actor, err := uc.authorizer.ScopeRules(ctx, userID)
	if err != nil {
		return Result{}, err
	}
	typeIDs, err := uc.stores.ActiveArticleTypeIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	levelIDs, err := uc.stores.ActiveArticleLevelIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	allowed := make([]domain.ArticleTypeID, 0, len(typeIDs))
	for _, typeID := range typeIDs {
		if uc.canCreateAnyLevel(actor, typeID, levelIDs) {
			allowed = append(allowed, typeID)
		}
	}
	if len(allowed) == 0 {
		return Result{Types: make([]domain.ArticleType, 0)}, nil
	}
	items, next, prev, err := uc.stores.ListArticleTypesByIDs(
		ctx,
		allowed,
		cmd.Search,
		cmd.Cursor,
		cmd.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Types:      items,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}

func (uc *UseCase) canCreateAnyLevel(
	actor ports.AuthorizationActor,
	typeID domain.ArticleTypeID,
	levelIDs []domain.ArticleLevelID,
) bool {
	for _, levelID := range levelIDs {
		if uc.authorizer.AllowsTypeLevel(
			actor,
			typeID,
			levelID,
			permissions.ArticleCreate,
		) {
			return true
		}
	}
	return false
}
