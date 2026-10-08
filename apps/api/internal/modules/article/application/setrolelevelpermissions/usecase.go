package setrolelevelpermissions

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
	ActorID, LevelID, RoleID uuid.UUID
	Grants                   []Grant
}

type prepared struct {
	grant domain.ScopedPermission
	key   string
}

type UseCase struct {
	store        ports.ScopedPermissionStore
	refs         ports.PermissionReferenceRepository
	roles        ports.RoleReferenceRepository
	catalog      ports.CatalogStore
	authorizer   *authorize.Checker
	audit        ports.AuditAppender
	transactions tx.Manager
	clock        clock.Clock
}

func New(
	s ports.ScopedPermissionStore,
	p ports.PermissionReferenceRepository,
	r ports.RoleReferenceRepository,
	c ports.CatalogStore,
	a *authorize.Checker,
	d ports.AuditAppender,
	t tx.Manager,
	k clock.Clock,
) *UseCase {
	return &UseCase{store: s, refs: p, roles: r, catalog: c, authorizer: a, audit: d, transactions: t, clock: k}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) error {
	actor, e := domain.NewUserID(cmd.ActorID)
	if e != nil {
		return e
	}
	target, e := domain.NewRoleID(cmd.RoleID)
	if e != nil {
		return e
	}
	scope, e := domain.NewArticleLevelID(cmd.LevelID)
	if e != nil {
		return e
	}
	if e = uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); e != nil {
		return e
	}
	now := uc.clock.Now()
	values, e := uc.prepare(ctx, actor, target, scope, cmd.Grants, now)
	if e != nil {
		return e
	}
	entity := cmd.LevelID
	return uc.transactions.Within(ctx, func(ctx context.Context) error {
		if _, e := uc.catalog.ArticleLevelByIDForUpdate(ctx, scope); e != nil {
			return e
		}
		if e := uc.roles.Lock(ctx, target); e != nil {
			return e
		}
		for _, v := range values {
			changed, e := uc.store.SetRoleLevelPermission(ctx, v.grant)
			if e != nil {
				return e
			}
			if changed {
				m, _ := json.Marshal(
					map[string]any{
						"target_type":    "role",
						"target_id":      cmd.RoleID,
						"scope":          "level",
						"scope_id":       cmd.LevelID,
						"permission_key": v.key,
						"effect":         v.grant.Effect(),
					},
				)
				e = uc.audit.Append(
					ctx,
					ports.AuditEvent{
						ActorID:    actor,
						Action:     "article.level_permission_set",
						EntityType: "article_level",
						EntityID:   &entity,
						Metadata:   m,
						CreatedAt:  now,
					},
				)
				if e != nil {
					return e
				}
			}
		}
		return nil
	})
}

func (uc *UseCase) prepare(
	ctx context.Context,
	a domain.UserID,
	r domain.RoleID,
	s domain.ArticleLevelID,
	in []Grant,
	now time.Time,
) ([]prepared, error) {
	if len(in) == 0 || len(in) > MaxGrants {
		return nil, ErrInvalidBatch
	}
	seen := map[uuid.UUID]struct{}{}
	out := make([]prepared, 0, len(in))
	for _, x := range in {
		if _, ok := seen[x.PermissionID]; ok || !x.Effect.Valid() {
			return nil, ErrInvalidBatch
		}
		seen[x.PermissionID] = struct{}{}
		id, e := domain.NewPermissionID(x.PermissionID)
		if e != nil {
			return nil, ErrInvalidBatch
		}
		key, e := uc.refs.KeyByID(ctx, id)
		if e != nil {
			return nil, e
		}
		if !permissions.AllowsScope(key, permissions.ScopeArticleLevel) || key == permissions.SystemAdmin {
			return nil, apperror.ErrInvalidPermissionScope
		}
		g, e := domain.NewRoleLevelPermission(r, s, id, x.Effect, a, now)
		if e != nil {
			return nil, e
		}
		out = append(out, prepared{g, key})
	}
	return out, nil
}
