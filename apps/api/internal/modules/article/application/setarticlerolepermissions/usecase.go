package setarticlerolepermissions

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

const MaxGrants = 32

var ErrInvalidBatch = apperror.New(
	apperror.InvalidArgument,
	"invalid_permission_batch",
	"grants must contain between 1 and 32 unique permissions",
)

type Grant struct {
	PermissionID uuid.UUID
	Effect       enums.PermissionEffect
}

type Command struct {
	ActorID, ArticleID, RoleID uuid.UUID
	Grants                     []Grant
}

type prepared struct {
	grant domain.RolePermission
	key   string
}

type UseCase struct {
	articles     ports.ArticleStore
	catalog      ports.CatalogStore
	store        ports.PermissionStore
	refs         ports.PermissionReferenceRepository
	roles        ports.RoleReferenceRepository
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	articles ports.ArticleStore,
	catalog ports.CatalogStore,
	store ports.PermissionStore,
	refs ports.PermissionReferenceRepository,
	roles ports.RoleReferenceRepository,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		catalog:      catalog,
		store:        store,
		refs:         refs,
		roles:        roles,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	now := uc.clock.Now()
	actor, articleID, roleID, values, err := uc.prepare(ctx, cmd, now)
	if err != nil {
		return err
	}
	entityID := cmd.ArticleID
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		article, err := uc.articles.ByIDForUpdate(ctx, articleID)
		if err != nil {
			return err
		}
		typeValue, err := uc.catalog.ArticleTypeByID(ctx, article.ArticleTypeID())
		if err != nil {
			return err
		}
		if err = uc.authorizer.CheckVisibleArticle(ctx, actor, article, typeValue, permissions.ArticleManagePermissions); err != nil {
			return err
		}
		if err = uc.roles.Lock(ctx, roleID); err != nil {
			return err
		}
		for _, value := range values {
			changed, err := uc.store.SetRolePermission(ctx, value.grant)
			if err != nil {
				return err
			}
			if changed {
				metadata, marshalErr := json.Marshal(
					map[string]any{
						"target_type":    "role",
						"target_id":      cmd.RoleID,
						"permission_id":  value.grant.PermissionID().UUID(),
						"permission_key": value.key,
						"effect":         value.grant.Effect(),
					},
				)
				if marshalErr != nil {
					return marshalErr
				}
				err = uc.audit.Append(
					ctx,
					ports.AuditEvent{
						ActorID:    actor,
						Action:     "article.role_permission_set",
						EntityType: "article",
						EntityID:   &entityID,
						Metadata:   metadata,
						CreatedAt:  now,
					},
				)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (uc *UseCase) prepare(
	ctx context.Context,
	cmd Command,
	now time.Time,
) (domain.UserID, domain.ArticleID, domain.RoleID, []prepared, error) {
	if len(cmd.Grants) == 0 || len(cmd.Grants) > MaxGrants {
		return domain.UserID{}, domain.ArticleID{}, domain.RoleID{}, nil, ErrInvalidBatch
	}
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return actor, domain.ArticleID{}, domain.RoleID{}, nil, err
	}
	articleID, err := domain.NewArticleID(cmd.ArticleID)
	if err != nil {
		return actor, articleID, domain.RoleID{}, nil, err
	}
	roleID, err := domain.NewRoleID(cmd.RoleID)
	if err != nil {
		return actor, articleID, roleID, nil, err
	}
	seen := map[uuid.UUID]struct{}{}
	values := make([]prepared, 0, len(cmd.Grants))
	for _, item := range cmd.Grants {
		if _, ok := seen[item.PermissionID]; ok || !item.Effect.Valid() {
			return actor, articleID, roleID, nil, ErrInvalidBatch
		}
		seen[item.PermissionID] = struct{}{}
		permissionID, err := domain.NewPermissionID(item.PermissionID)
		if err != nil {
			return actor, articleID, roleID, nil, ErrInvalidBatch
		}
		key, err := uc.refs.KeyByID(ctx, permissionID)
		if err != nil {
			return actor, articleID, roleID, nil, err
		}
		if !permissions.AllowsScope(key, permissions.ScopeArticle) || key == permissions.SystemAdmin {
			return actor, articleID, roleID, nil, apperror.ErrInvalidPermissionScope
		}
		grant, err := domain.NewRolePermission(articleID, roleID, permissionID, item.Effect, actor, now)
		if err != nil {
			return actor, articleID, roleID, nil, err
		}
		values = append(values, prepared{grant: grant, key: key})
	}
	return actor, articleID, roleID, values, nil
}
