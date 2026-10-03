package listcreateoptions

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

var errUnsupportedKind = apperror.New(
	apperror.InvalidArgument,
	"invalid_kind",
	"invalid create option kind",
)

type Command struct {
	ActorID       uuid.UUID
	Kind          string
	ArticleTypeID uuid.UUID
	Search        string
	Cursor        string
	Limit         int32
}

type Result struct {
	Types      []domain.ArticleType
	Levels     []domain.ArticleLevel
	NextCursor string
	PrevCursor string
}

type Authorizer interface {
	ScopeRules(ctx context.Context, userID domain.UserID) (authorize.Actor, error)
	AllowsTypeLevel(
		actor authorize.Actor,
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

func (useCase *UseCase) Execute(ctx context.Context, command Command) (Result, error) {
	userID, err := domain.NewUserID(command.ActorID)
	if err != nil {
		return Result{}, err
	}
	switch command.Kind {
	case "types":
		return useCase.types(ctx, userID, command)
	case "levels":
		return useCase.levels(ctx, userID, command)
	default:
		return Result{}, errUnsupportedKind
	}
}

func (useCase *UseCase) types(
	ctx context.Context,
	userID domain.UserID,
	command Command,
) (Result, error) {
	actor, err := useCase.authorizer.ScopeRules(ctx, userID)
	if err != nil {
		return Result{}, err
	}
	typeIDs, err := useCase.stores.ActiveArticleTypeIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	levelIDs, err := useCase.stores.ActiveArticleLevelIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	allowed := make([]domain.ArticleTypeID, 0, len(typeIDs))
	for _, typeID := range typeIDs {
		if useCase.canCreateAnyLevel(actor, typeID, levelIDs) {
			allowed = append(allowed, typeID)
		}
	}
	if len(allowed) == 0 {
		return Result{Types: make([]domain.ArticleType, 0)}, nil
	}
	items, next, previous, err := useCase.stores.ListArticleTypesByIDs(
		ctx,
		allowed,
		command.Search,
		command.Cursor,
		command.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{Types: items, NextCursor: next, PrevCursor: previous}, nil
}

func (useCase *UseCase) levels(
	ctx context.Context,
	userID domain.UserID,
	command Command,
) (Result, error) {
	typeID, err := domain.NewArticleTypeID(command.ArticleTypeID)
	if err != nil {
		return Result{}, err
	}
	actor, err := useCase.authorizer.ScopeRules(ctx, userID)
	if err != nil {
		return Result{}, err
	}
	typeIDs, err := useCase.stores.ActiveArticleTypeIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	if !containsTypeID(typeIDs, typeID) {
		return Result{Levels: make([]domain.ArticleLevel, 0)}, nil
	}
	levelIDs, err := useCase.stores.ActiveArticleLevelIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	allowed := make([]domain.ArticleLevelID, 0, len(levelIDs))
	for _, levelID := range levelIDs {
		if useCase.authorizer.AllowsTypeLevel(actor, typeID, levelID, permissions.ArticleCreate) {
			allowed = append(allowed, levelID)
		}
	}
	if len(allowed) == 0 {
		return Result{Levels: make([]domain.ArticleLevel, 0)}, nil
	}
	items, next, previous, err := useCase.stores.ListArticleLevelsByIDs(
		ctx,
		allowed,
		command.Search,
		command.Cursor,
		command.Limit,
	)
	if err != nil {
		return Result{}, err
	}
	return Result{Levels: items, NextCursor: next, PrevCursor: previous}, nil
}

func (useCase *UseCase) canCreateAnyLevel(
	actor authorize.Actor,
	typeID domain.ArticleTypeID,
	levelIDs []domain.ArticleLevelID,
) bool {
	for _, levelID := range levelIDs {
		if useCase.authorizer.AllowsTypeLevel(actor, typeID, levelID, permissions.ArticleCreate) {
			return true
		}
	}
	return false
}

func containsTypeID(ids []domain.ArticleTypeID, target domain.ArticleTypeID) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
