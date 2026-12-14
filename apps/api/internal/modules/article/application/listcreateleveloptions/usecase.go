package listcreateleveloptions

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
	ActorID       uuid.UUID
	ArticleTypeID uuid.UUID
	Search        string
	Cursor        string
	Limit         int32
}

type Result struct {
	Levels     []domain.ArticleLevel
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
			"failed to list creatable article levels",
			zap.String("stage", "list_creatable_levels"),
			zap.String("actor_id", cmd.ActorID.String()),
		)
		return Result{}, err
	}
	log.Debug(
		"creatable article levels listed",
		zap.String("stage", "list_creatable_levels_complete"),
		zap.String("actor_id", cmd.ActorID.String()),
	)
	return result, nil
}

func (uc *UseCase) execute(ctx context.Context, cmd Command) (Result, error) {
	userID, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	typeID, err := domain.NewArticleTypeID(cmd.ArticleTypeID)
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
	if !containsTypeID(typeIDs, typeID) {
		return Result{Levels: make([]domain.ArticleLevel, 0)}, nil
	}
	levelIDs, err := uc.stores.ActiveArticleLevelIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	allowed := make([]domain.ArticleLevelID, 0, len(levelIDs))
	for _, levelID := range levelIDs {
		if uc.authorizer.AllowsTypeLevel(
			actor,
			typeID,
			levelID,
			permissions.ArticleCreate,
		) {
			allowed = append(allowed, levelID)
		}
	}
	if len(allowed) == 0 {
		return Result{Levels: make([]domain.ArticleLevel, 0)}, nil
	}
	items, next, prev, err := uc.stores.ListArticleLevelsByIDs(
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
		Levels:     items,
		NextCursor: next,
		PrevCursor: prev,
	}, nil
}

func containsTypeID(ids []domain.ArticleTypeID, target domain.ArticleTypeID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
