package getlevel

import (
	"context"
	"errors"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

// Command carries the raw path identifier. An article level is addressable by ID
// or key, and resolving that belongs to the use case rather than the transport.
type Command struct {
	ActorID    uuid.UUID
	Identifier string
}

type UseCase struct {
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(catalog ports.CatalogStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{catalog: catalog, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.ArticleLevel, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return domain.ArticleLevel{}, err
	}
	// Only a missing ID falls back to the key: a permission, validation, or
	// infrastructure failure must surface instead of triggering another lookup.
	if id, parseErr := uuid.Parse(cmd.Identifier); parseErr == nil {
		if id == uuid.Nil() {
			// A nil UUID is a path value the client chose: answer like any other
			// unknown identifier instead of failing while building the value.
			return domain.ArticleLevel{}, ports.ErrArticleLevelNotFound
		}
		levelID, idErr := domain.NewArticleLevelID(id)
		if idErr != nil {
			return domain.ArticleLevel{}, idErr
		}
		value, byIDErr := uc.catalog.ArticleLevelByID(ctx, levelID)
		if byIDErr == nil {
			return value, nil
		}
		if !errors.Is(byIDErr, ports.ErrArticleLevelNotFound) {
			return domain.ArticleLevel{}, byIDErr
		}
	}
	key, keyErr := domain.ValidateCatalogKey(cmd.Identifier)
	if keyErr != nil {
		return domain.ArticleLevel{}, apperror.Wrap(
			"article.GetLevel",
			apperror.InvalidArgument,
			"invalid_article_level_key",
			"article level key is invalid",
			keyErr,
		)
	}
	return uc.catalog.ArticleLevelByKey(ctx, key)
}
