package authorize

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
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
	log := middleware.LoggerFrom(ctx)
	grants, err := c.reader.GlobalRules(ctx, userID)
	if err != nil {
		return err
	}
	if key != "system.admin" && decision(grants.Direct, "system.admin") == enums.PermissionEffectAllow {
		return nil
	}
	if key == "system.admin" {
		if decision(grants.Direct, key) == enums.PermissionEffectAllow {
			return nil
		}
		log.Warn(
			"global authorization denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", userID.String()),
			zap.String("permission", key),
		)
		return ErrForbidden
	}
	if direct := decision(grants.Direct, key); direct == enums.PermissionEffectAllow {
		return nil
	} else if direct == enums.PermissionEffectDeny || roleDecision(grants, key) != enums.PermissionEffectAllow {
		log.Warn(
			"global authorization denied",
			zap.String("stage", "authorize"),
			zap.String("actor_id", userID.String()),
			zap.String("permission", key),
		)
		return ErrForbidden
	}
	return nil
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
