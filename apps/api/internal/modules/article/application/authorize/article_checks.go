package authorize

import (
	"context"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

func (c *Checker) CheckArticle(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	actor, err := c.reader.ArticleRules(ctx, actorID, article.ID(), article.ArticleTypeID(), article.ArticleLevelID())
	if err != nil {
		return err
	}
	return checkArticle(ctx, actor, actorID, article, articleType, permission)
}

func (c *Checker) CheckVisibleArticle(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	actor, err := c.reader.ArticleRules(ctx, actorID, article.ID(), article.ArticleTypeID(), article.ArticleLevelID())
	if err != nil {
		return err
	}
	return c.CheckVisibleArticleWithActor(ctx, actor, actorID, article, articleType, permission)
}

func (c *Checker) CheckVisibleArticleWithActor(
	ctx context.Context,
	actor ports.AuthorizationActor,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	permission string,
) error {
	if err := checkArticle(ctx, actor, actorID, article, articleType, permissions.ArticleView); err != nil {
		if errors.Is(err, ErrForbidden) {
			return ports.ErrArticleNotFound
		}
		return err
	}
	if permission == permissions.ArticleView {
		return nil
	}
	return checkArticle(ctx, actor, actorID, article, articleType, permission)
}

func (c *Checker) EffectiveArticleCapabilities(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	keys []string,
) ([]string, error) {
	actor, err := c.reader.ArticleRules(
		ctx,
		actorID,
		article.ID(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
	)
	if err != nil {
		return nil, err
	}
	if !articleAllowed(actor, actorID, article, articleType, permissions.ArticleView) {
		return nil, ports.ErrArticleNotFound
	}
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		if articleAllowed(actor, actorID, article, articleType, key) {
			result = append(result, key)
		}
	}
	return result, nil
}

// CheckArticlePermission loads the article rules once, enforces the required
// permission through CheckVisibleArticleWithActor, and reports whether the
// optional permission is also granted. The optional permission is never
// required and its absence is not logged as a denial, so callers can branch on
// an optional capability without noisy audit logs.
func (c *Checker) CheckArticlePermission(
	ctx context.Context,
	actorID domain.UserID,
	article domain.Article,
	articleType domain.ArticleType,
	required, optional string,
) (bool, error) {
	actor, err := c.reader.ArticleRules(
		ctx,
		actorID,
		article.ID(),
		article.ArticleTypeID(),
		article.ArticleLevelID(),
	)
	if err != nil {
		return false, err
	}
	if err := c.CheckVisibleArticleWithActor(ctx, actor, actorID, article, articleType, required); err != nil {
		return false, err
	}
	if optional == "" {
		return false, nil
	}
	return articleAllowed(actor, actorID, article, articleType, optional), nil
}
