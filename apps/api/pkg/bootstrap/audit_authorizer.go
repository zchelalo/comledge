package bootstrap

import (
	"context"
	"errors"

	articleauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	articleDomain "github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	articleports "github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	auditapp "github.com/zchelalo/comledge/apps/api/internal/modules/audit/application/listbyentity"
	userauthorize "github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	userdomain "github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type AuditAuthorizer struct {
	articles       articleports.ArticleStore
	catalog        articleports.CatalogStore
	articleChecker *articleauthorize.Checker
	userChecker    *userauthorize.Checker
}

func NewAuditAuthorizer(
	articles articleports.ArticleStore,
	catalog articleports.CatalogStore,
	articleChecker *articleauthorize.Checker,
	userChecker *userauthorize.Checker,
) *AuditAuthorizer {
	return &AuditAuthorizer{
		articles:       articles,
		catalog:        catalog,
		articleChecker: articleChecker,
		userChecker:    userChecker,
	}
}

var _ auditapp.Authorizer = (*AuditAuthorizer)(nil)

func (a *AuditAuthorizer) CheckAuditAccess(ctx context.Context, request auditapp.AccessRequest) error {
	if request.EntityType == "article" {
		return a.checkArticle(ctx, request)
	}
	actor, err := userdomain.NewUserID(request.ActorID)
	if err != nil {
		return err
	}
	permission := map[string]string{
		"user":          permissions.UserManage,
		"role":          permissions.RoleManage,
		"permission":    permissions.RoleManage,
		"article_type":  permissions.ArticleTypeManage,
		"article_level": permissions.ArticleLevelManage,
		"section":       permissions.SectionManage,
	}[request.EntityType]
	if permission == "" {
		return auditapp.ErrInvalidEntityType
	}
	if err = a.userChecker.Check(ctx, actor, permission); err != nil {
		return err
	}
	return nil
}

func (a *AuditAuthorizer) checkArticle(ctx context.Context, request auditapp.AccessRequest) error {
	actor, err := articleDomain.NewUserID(request.ActorID)
	if err != nil {
		return err
	}
	articleID, err := articleDomain.NewArticleID(request.EntityID)
	if err != nil {
		return err
	}
	article, err := a.articles.ByID(ctx, articleID)
	if errors.Is(err, articleports.ErrArticleNotFound) {
		return auditapp.ErrAuditEntityNotFound
	}
	if err != nil {
		return err
	}
	typeValue, err := a.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
	if err != nil {
		return err
	}
	if err = a.articleChecker.CheckVisibleArticle(ctx, actor, article, typeValue, permissions.ArticleViewAudit); err != nil {
		if errors.Is(err, articleauthorize.ErrForbidden) {
			return auditapp.ErrAuditEntityNotFound
		}
		if errors.Is(err, articleports.ErrArticleNotFound) {
			return auditapp.ErrAuditEntityNotFound
		}
		return err
	}
	return nil
}
