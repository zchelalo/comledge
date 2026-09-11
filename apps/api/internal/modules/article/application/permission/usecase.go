package permission

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	articles             ports.ArticleStore
	catalog              ports.CatalogStore
	permissions          ports.PermissionStore
	permissionReferences ports.PermissionReferenceRepository
	userReferences       ports.UserReferenceRepository
	roleReferences       ports.RoleReferenceRepository
	authorizer           *authorize.Checker
	clock                clock.Clock
	audit                ports.AuditAppender
	transactions         tx.Manager
}

func New(articles ports.ArticleStore, catalog ports.CatalogStore, permissions ports.PermissionStore, permissionReferences ports.PermissionReferenceRepository, userReferences ports.UserReferenceRepository, roleReferences ports.RoleReferenceRepository, authorizer *authorize.Checker, audit ports.AuditAppender, transactions tx.Manager, clock clock.Clock) *UseCase {
	return &UseCase{articles: articles, catalog: catalog, permissions: permissions, permissionReferences: permissionReferences, userReferences: userReferences, roleReferences: roleReferences, authorizer: authorizer, audit: audit, transactions: transactions, clock: clock}
}

func (uc *UseCase) SetUser(ctx context.Context, cmd UserCommand) error {
	actor, articleID, userID, permissionID, key, err := uc.validateUserCommand(ctx, cmd)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	return uc.mutateArticle(ctx, actor, articleID, userID.UUID(), func(ctx context.Context) error { return uc.userReferences.Lock(ctx, userID) }, func(ctx context.Context, article domain.Article) (bool, error) {
		grant, err := domain.NewUserPermission(article.ID(), userID, permissionID, cmd.Effect, actor, now)
		if err != nil {
			return false, err
		}
		return uc.permissions.SetUserPermission(ctx, grant)
	}, "article.user_permission_set", now, key, userID.UUID())
}

func (uc *UseCase) SetRole(ctx context.Context, cmd RoleCommand) error {
	actor, articleID, roleID, permissionID, key, err := uc.validateRoleCommand(ctx, cmd)
	if err != nil {
		return err
	}
	now := uc.clock.Now()
	return uc.mutateArticle(ctx, actor, articleID, roleID.UUID(), func(ctx context.Context) error { return uc.roleReferences.Lock(ctx, roleID) }, func(ctx context.Context, article domain.Article) (bool, error) {
		grant, err := domain.NewRolePermission(article.ID(), roleID, permissionID, cmd.Effect, actor, now)
		if err != nil {
			return false, err
		}
		return uc.permissions.SetRolePermission(ctx, grant)
	}, "article.role_permission_set", now, key, roleID.UUID())
}

func (uc *UseCase) RemoveUser(ctx context.Context, cmd RemoveUserCommand) error {
	actor, articleID, userID, permissionID, err := uc.validateRemoveUser(ctx, cmd)
	if err != nil {
		return err
	}
	key, err := uc.permissionReferences.KeyByID(ctx, permissionID)
	if err != nil {
		return err
	}
	return uc.mutateArticle(ctx, actor, articleID, userID.UUID(), nil, func(ctx context.Context, article domain.Article) (bool, error) {
		return uc.permissions.RemoveUserPermission(ctx, article.ID(), userID, permissionID)
	}, "article.user_permission_removed", uc.clock.Now(), key, userID.UUID())
}

func (uc *UseCase) RemoveRole(ctx context.Context, cmd RemoveRoleCommand) error {
	actor, articleID, roleID, permissionID, err := uc.validateRemoveRole(ctx, cmd)
	if err != nil {
		return err
	}
	key, err := uc.permissionReferences.KeyByID(ctx, permissionID)
	if err != nil {
		return err
	}
	return uc.mutateArticle(ctx, actor, articleID, roleID.UUID(), nil, func(ctx context.Context, article domain.Article) (bool, error) {
		return uc.permissions.RemoveRolePermission(ctx, article.ID(), roleID, permissionID)
	}, "article.role_permission_removed", uc.clock.Now(), key, roleID.UUID())
}

func (uc *UseCase) mutateArticle(ctx context.Context, actor domain.UserID, articleID domain.ArticleID, targetID uuid.UUID, lockTarget func(context.Context) error, mutation func(context.Context, domain.Article) (bool, error), action string, now time.Time, permissionKey string, target uuid.UUID) error {
	log := middleware.LoggerFrom(ctx)
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		articleType, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, articleType, permissions.ArticleManagePermissions); err != nil {
			return err
		}
		if lockTarget != nil {
			if err := lockTarget(ctx); err != nil {
				return err
			}
		}
		changed, err := mutation(ctx, article)
		if err != nil {
			log.Error("failed to mutate article permission", zap.String("stage", "mutate_permission"), zap.String("article_id", articleID.String()), zap.String("target_id", targetID.String()), zap.Error(err))
			return err
		}
		if !changed {
			return nil
		}
		entityID := articleID.UUID()
		metadata, err := json.Marshal(map[string]string{"permission_key": permissionKey, "target_id": target.String()})
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: action, EntityType: "article", EntityID: &entityID, Metadata: metadata, CreatedAt: now})
	})
}

func (uc *UseCase) validateUserCommand(ctx context.Context, cmd UserCommand) (domain.UserID, domain.ArticleID, domain.UserID, domain.PermissionID, string, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", err
	}
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", err
	}
	key, err := uc.permissionReferences.KeyByID(ctx, permissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", err
	}
	if !permissions.AllowsScope(key, permissions.ScopeArticle) {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, "", apperror.ErrInvalidPermissionScope
	}
	return actor, articleID, userID, permissionID, key, nil
}

func (uc *UseCase) validateRoleCommand(ctx context.Context, cmd RoleCommand) (domain.UserID, domain.ArticleID, domain.RoleID, domain.PermissionID, string, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", err
	}
	key, err := uc.permissionReferences.KeyByID(ctx, permissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", err
	}
	if !permissions.AllowsScope(key, permissions.ScopeArticle) {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, "", apperror.ErrInvalidPermissionScope
	}
	return actor, articleID, roleID, permissionID, key, nil
}

func (uc *UseCase) validateRemoveUser(ctx context.Context, cmd RemoveUserCommand) (domain.UserID, domain.ArticleID, domain.UserID, domain.PermissionID, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, err
	}
	userID, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, err
	}
	if _, err = uc.permissionReferences.KeyByID(ctx, permissionID); err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.UserID{}, domain.PermissionID{}, err
	}
	return actor, articleID, userID, permissionID, nil
}

func (uc *UseCase) validateRemoveRole(ctx context.Context, cmd RemoveRoleCommand) (domain.UserID, domain.ArticleID, domain.RoleID, domain.PermissionID, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, err
	}
	permissionID, err := domain.NewPermissionID(cmd.PermissionID)
	if err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, err
	}
	if _, err = uc.permissionReferences.KeyByID(ctx, permissionID); err != nil {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, domain.PermissionID{}, err
	}
	return actor, articleID, roleID, permissionID, nil
}
