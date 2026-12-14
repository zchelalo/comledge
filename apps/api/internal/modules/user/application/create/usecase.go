package create

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/application/superadmin"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

var ErrInvalidAssignments = apperror.New(
	apperror.InvalidArgument,
	"invalid_user_assignments",
	"roles and grants must contain at most 32 unique items",
)

var ErrInvalidProfile = apperror.New(
	apperror.InvalidArgument,
	"invalid_profile_name",
	"first_name and first_last_name are required and name parts must be valid",
)

type Result struct {
	User              domain.User
	GeneratedPassword string
}

type preparedGrant struct {
	permission domain.Permission
	effect     enums.PermissionEffect
}

type UseCase struct {
	users        ports.UserStore
	roles        ports.RoleStore
	permissions  ports.PermissionStore
	grants       ports.GrantStore
	authorizer   *authorize.Checker
	superadmin   *superadmin.Guard
	audit        ports.AuditAppender
	transactions tx.Manager
	hasher       password.Hasher
	ids          idgen.Generator
	clock        clock.Clock
}

func New(
	users ports.UserStore,
	roles ports.RoleStore,
	permissionStore ports.PermissionStore,
	grants ports.GrantStore,
	authorizer *authorize.Checker,
	superadminGuard *superadmin.Guard,
	audit ports.AuditAppender,
	transactions tx.Manager,
	hasher password.Hasher,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		users:        users,
		roles:        roles,
		permissions:  permissionStore,
		grants:       grants,
		authorizer:   authorizer,
		superadmin:   superadminGuard,
		audit:        audit,
		transactions: transactions,
		hasher:       hasher,
		ids:          ids,
		clock:        clock,
	}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (Result, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return Result{}, err
	}
	if err = uc.authorizer.Check(ctx, actor, permissions.UserManage); err != nil {
		return Result{}, err
	}
	email, err := domain.NewEmail(cmd.Email)
	if err != nil {
		return Result{}, apperror.New(
			apperror.InvalidArgument,
			"invalid_user_email",
			"email is invalid",
		).Because(err)
	}
	name, err := domain.NewPersonName(
		cmd.FirstName,
		cmd.SecondName,
		cmd.FirstLastName,
		cmd.SecondLastName,
	)
	if err != nil || !name.HasName() {
		return Result{}, ErrInvalidProfile.Because(err)
	}
	if len(cmd.RoleIDs) > MaxAssignments || len(cmd.Grants) > MaxAssignments {
		return Result{}, ErrInvalidAssignments
	}
	if existing, loadErr := uc.users.ByEmailIncludingDeleted(ctx, email); loadErr == nil {
		if existing.IsDeleted() {
			return Result{}, ports.ErrEmailBelongsToDeactivatedUser
		}
		return Result{}, ports.ErrEmailTaken
	} else if !errors.Is(loadErr, ports.ErrUserNotFound) {
		return Result{}, loadErr
	}
	roleIDs, err := parseRoleIDs(cmd.RoleIDs)
	if err != nil {
		return Result{}, err
	}
	prepared, containsSystemAdmin, err := uc.prepareGrants(ctx, cmd.Grants)
	if err != nil {
		return Result{}, err
	}
	if containsSystemAdmin {
		if err = uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); err != nil {
			return Result{}, ports.ErrSystemAdminRequiresSuperadmin
		}
	}
	plainText, err := password.Generate()
	if err != nil {
		return Result{}, err
	}
	passwordHash, err := uc.hasher.Hash(ctx, plainText)
	if err != nil {
		return Result{}, err
	}
	id, err := domain.NewUserID(uc.ids.NewUUID())
	if err != nil {
		return Result{}, err
	}
	now := uc.clock.Now()
	user := domain.NewUser(id, email, now)
	user.ChangeName(name, now)
	metadata, err := json.Marshal(
		map[string]any{"email": email.String(), "roles": len(roleIDs), "permissions": len(prepared)},
	)
	if err != nil {
		return Result{}, err
	}

	err = uc.transactions.Within(ctx, func(ctx context.Context) error {
		if containsSystemAdmin {
			if lockErr := uc.superadmin.Lock(ctx); lockErr != nil {
				return lockErr
			}
			if checkErr := uc.authorizer.Check(ctx, actor, permissions.SystemAdmin); checkErr != nil {
				return ports.ErrSystemAdminRequiresSuperadmin
			}
		}
		if createErr := uc.users.Create(ctx, user, passwordHash); createErr != nil {
			return createErr
		}
		for _, roleID := range roleIDs {
			if _, roleErr := uc.roles.ByIDForUpdate(ctx, roleID); roleErr != nil {
				return roleErr
			}
			if _, roleErr := uc.grants.AssignRole(ctx, domain.NewUserRole(id, roleID, actor, now)); roleErr != nil {
				return roleErr
			}
			roleMetadata, roleErr := json.Marshal(map[string]any{"role_id": roleID.UUID()})
			if roleErr != nil {
				return roleErr
			}
			entityID := id.UUID()
			if roleErr = uc.audit.Append(ctx, ports.AuditEvent{
				ActorID:    actor.UUID(),
				Action:     "user.role_assigned",
				EntityType: "user",
				EntityID:   &entityID,
				Metadata:   roleMetadata,
				CreatedAt:  now,
			}); roleErr != nil {
				return roleErr
			}
		}
		for _, item := range prepared {
			grant, grantErr := domain.NewUserPermission(
				id,
				item.permission.ID(),
				item.effect,
				actor,
				now,
			)
			if grantErr != nil {
				return grantErr
			}
			if _, grantErr = uc.grants.SetPermission(ctx, grant); grantErr != nil {
				return grantErr
			}
			grantMetadata, grantErr := json.Marshal(map[string]any{
				"permission_id":  item.permission.ID().UUID(),
				"permission_key": item.permission.Key().String(),
				"effect":         item.effect,
			})
			if grantErr != nil {
				return grantErr
			}
			entityID := id.UUID()
			if grantErr = uc.audit.Append(ctx, ports.AuditEvent{
				ActorID:    actor.UUID(),
				Action:     "user.permission_set",
				EntityType: "user",
				EntityID:   &entityID,
				Metadata:   grantMetadata,
				CreatedAt:  now,
			}); grantErr != nil {
				return grantErr
			}
		}
		entityID := id.UUID()
		return uc.audit.Append(ctx, ports.AuditEvent{
			ActorID:    actor.UUID(),
			Action:     "user.created",
			EntityType: "user",
			EntityID:   &entityID,
			Metadata:   metadata,
			CreatedAt:  now,
		})
	})
	if err != nil {
		middleware.LogFailure(
			middleware.LoggerFrom(ctx),
			err,
			"failed to create user",
			zap.String("stage", "create_user"),
		)
		return Result{}, err
	}
	return Result{User: user, GeneratedPassword: plainText}, nil
}
