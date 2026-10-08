package setusertypepermissions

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
	ActorID, TypeID, UserID uuid.UUID
	Grants                  []Grant
}

type prepared struct {
	grant domain.ScopedPermission
	key   string
}

type UseCase struct {
	store        ports.ScopedPermissionStore
	refs         ports.PermissionReferenceRepository
	users        ports.UserReferenceRepository
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	store ports.ScopedPermissionStore,
	refs ports.PermissionReferenceRepository,
	users ports.UserReferenceRepository,
	catalog ports.CatalogStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		store:        store,
		refs:         refs,
		users:        users,
		catalog:      catalog,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	target, err := domain.NewUserID(cmd.UserID)
	if err != nil {
		return err
	}
	scope, err := domain.NewArticleTypeID(cmd.TypeID)
	if err != nil {
		return err
	}
	if err = uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleTypeManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	values, err := uc.prepare(ctx, actor, target, scope, cmd.Grants, now)
	if err != nil {
		return err
	}
	entity := cmd.TypeID
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, err := uc.catalog.ArticleTypeByIDForUpdate(ctx, scope); err != nil {
			return err
		}
		if err := uc.users.Lock(ctx, target); err != nil {
			return err
		}
		for _, v := range values {
			changed, err := uc.store.SetUserTypePermission(ctx, v.grant)
			if err != nil {
				return err
			}
			if changed {
				metadata, _ := json.Marshal(
					map[string]any{
						"target_type":    "user",
						"target_id":      cmd.UserID,
						"scope":          "type",
						"scope_id":       cmd.TypeID,
						"permission_key": v.key,
						"effect":         v.grant.Effect(),
					},
				)
				err = uc.audit.Append(
					ctx,
					ports.AuditEvent{
						ActorID:    actor,
						Action:     "article.type_permission_set",
						EntityType: "article_type",
						EntityID:   &entity,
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
	actor, target domain.UserID,
	scope domain.ArticleTypeID,
	input []Grant,
	now time.Time,
) ([]prepared, error) {
	if len(input) == 0 || len(input) > MaxGrants {
		return nil, ErrInvalidBatch
	}
	seen := map[uuid.UUID]struct{}{}
	result := make([]prepared, 0, len(input))
	for _, item := range input {
		if _, ok := seen[item.PermissionID]; ok || !item.Effect.Valid() {
			return nil, ErrInvalidBatch
		}
		seen[item.PermissionID] = struct{}{}
		id, err := domain.NewPermissionID(item.PermissionID)
		if err != nil {
			return nil, ErrInvalidBatch
		}
		key, err := uc.refs.KeyByID(ctx, id)
		if err != nil {
			return nil, err
		}
		if !permissions.AllowsScope(key, permissions.ScopeArticleType) || key == permissions.SystemAdmin {
			return nil, apperror.ErrInvalidPermissionScope
		}
		grant, err := domain.NewUserTypePermission(target, scope, id, item.Effect, actor, now)
		if err != nil {
			return nil, err
		}
		result = append(result, prepared{grant: grant, key: key})
	}
	return result, nil
}
