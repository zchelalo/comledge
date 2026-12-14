package authorize

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrForbidden = apperror.New(apperror.Forbidden, "forbidden", "the requested operation is not allowed")

type Rule struct {
	Key    string
	Effect enums.PermissionEffect
}

type Reader interface {
	GlobalRules(ctx context.Context, userID domain.UserID) (Grants, error)
}

type Grants struct {
	Direct  []Rule
	RoleIDs []domain.RoleID
	Roles   map[domain.RoleID][]Rule
}

type Checker struct {
	reader Reader
}

func NewChecker(
	reader Reader,
) *Checker {
	return &Checker{
		reader: reader,
	}
}

func (c *Checker) Check(ctx context.Context, userID domain.UserID, key string) error {
	grants, err := c.reader.GlobalRules(ctx, userID)
	if err != nil {
		return err
	}
	if allows(grants, key) {
		return nil
	}
	logDenied(ctx, userID, key)
	return ErrForbidden
}

func (c *Checker) CheckAny(ctx context.Context, userID domain.UserID, keys ...string) error {
	grants, err := c.reader.GlobalRules(ctx, userID)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if allows(grants, key) {
			return nil
		}
	}
	if len(keys) > 0 {
		logDenied(ctx, userID, keys[0])
	}
	return ErrForbidden
}

func (c *Checker) Capabilities(
	ctx context.Context,
	userID domain.UserID,
	keys []string,
) ([]string, error) {
	grants, err := c.reader.GlobalRules(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		if allows(grants, key) {
			result = append(result, key)
		}
	}
	return result, nil
}

func allows(grants Grants, key string) bool {
	if key != permissions.SystemAdmin && decision(grants.Direct, permissions.SystemAdmin) == enums.PermissionEffectAllow {
		return true
	}
	if key == permissions.SystemAdmin {
		return decision(grants.Direct, key) == enums.PermissionEffectAllow
	}
	if direct := decision(grants.Direct, key); direct != "" {
		return direct == enums.PermissionEffectAllow
	}
	return roleDecision(grants, key) == enums.PermissionEffectAllow
}

func logDenied(ctx context.Context, userID domain.UserID, key string) {
	middleware.LoggerFrom(ctx).Warn(
		"global authorization denied",
		zap.String("stage", "authorize"),
		zap.String("actor_id", userID.String()),
		zap.String("permission", key),
	)
}

func roleDecision(grants Grants, key string) enums.PermissionEffect {
	for _, roleID := range grants.RoleIDs {
		if decision(grants.Roles[roleID], key) == enums.PermissionEffectDeny {
			return enums.PermissionEffectDeny
		}
	}
	for _, roleID := range grants.RoleIDs {
		if decision(grants.Roles[roleID], key) == enums.PermissionEffectAllow {
			return enums.PermissionEffectAllow
		}
	}
	return ""
}

func decision(rules []Rule, key string) enums.PermissionEffect {
	for _, rule := range rules {
		if rule.Key == key && rule.Effect == enums.PermissionEffectDeny {
			return rule.Effect
		}
	}
	for _, rule := range rules {
		if rule.Key == key {
			return rule.Effect
		}
	}
	return ""
}
