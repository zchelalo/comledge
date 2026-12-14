package firstadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"uuid"

	userdomain "github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

// PermissionReader resolves a permission by its key.
type PermissionReader interface {
	ByKey(ctx context.Context, key userdomain.Key) (userdomain.Permission, error)
}

// UserStore creates the account and counts every user row, including the
// soft-deleted ones, so provisioning can distinguish an empty database from one
// that needs manual recovery.
type UserStore interface {
	CountAll(ctx context.Context) (int64, error)
	Create(ctx context.Context, user userdomain.User, passwordHash string) error
}

// SuperadminStore serializes provisioning on the system.admin row and counts the
// active direct superadmins.
type SuperadminStore interface {
	LockPermission(ctx context.Context, permissionID userdomain.PermissionID) error

	CountActiveDirectSuperadmins(ctx context.Context, permissionID userdomain.PermissionID) (int64, error)
}

// GrantStore assigns the initial system.admin grant.
type GrantStore interface {
	SetPermission(ctx context.Context, grant userdomain.UserPermission) (bool, error)
}

// AuditEvent is the minimal event shape provisioning appends. The composition
// root adapts it to the audit module.
type AuditEvent struct {
	ID         uuid.UUID
	Action     string
	EntityType string
	EntityID   *uuid.UUID
	Metadata   json.RawMessage
	CreatedAt  time.Time
}

// AuditAppender appends an audit event inside the active transaction.
type AuditAppender interface {
	Append(ctx context.Context, event AuditEvent) error
}

// Provisioner creates the initial superadmin. Every dependency is a narrow port,
// so provisioning never executes SQL outside the owning module adapters.
type Provisioner struct {
	permissionReader PermissionReader
	users            UserStore
	superadmins      SuperadminStore
	grants           GrantStore
	audit            AuditAppender
	transactions     tx.Manager
	hasher           password.Hasher
	ids              idgen.Generator
	clock            clock.Clock
}

func New(
	permissionReader PermissionReader,
	users UserStore,
	superadmins SuperadminStore,
	grants GrantStore,
	audit AuditAppender,
	transactions tx.Manager,
	hasher password.Hasher,
	ids idgen.Generator,
	clock clock.Clock,
) *Provisioner {
	return &Provisioner{
		permissionReader: permissionReader,
		users:            users,
		superadmins:      superadmins,
		grants:           grants,
		audit:            audit,
		transactions:     transactions,
		hasher:           hasher,
		ids:              ids,
		clock:            clock,
	}
}

// Provision creates the initial superadmin in a single transaction. The
// system.admin permission row is locked to serialize concurrent attempts. When
// the database already has an active direct superadmin it commits no changes.
func (provisioner *Provisioner) Provision(ctx context.Context, input *Input) (Result, error) {
	result := Result{}
	now := provisioner.clock.Now().UTC()
	err := provisioner.transactions.Within(ctx, func(ctx context.Context) error {
		permission, err := provisioner.systemAdmin(ctx)
		if err != nil {
			return err
		}
		if err = provisioner.superadmins.LockPermission(ctx, permission.ID()); err != nil {
			return fmt.Errorf("lock %s permission: %w", permissions.SystemAdmin, err)
		}
		userCount, err := provisioner.users.CountAll(ctx)
		if err != nil {
			return fmt.Errorf("count users: %w", err)
		}
		activeSuperadmins, err := provisioner.superadmins.CountActiveDirectSuperadmins(
			ctx,
			permission.ID(),
		)
		if err != nil {
			return fmt.Errorf("count active superadmins: %w", err)
		}
		decision, err := classify(userCount, activeSuperadmins)
		if err != nil {
			return err
		}
		if decision == actionNoop {
			return nil
		}
		if input == nil {
			return ErrDatabaseEmptyWithoutInput
		}
		return provisioner.create(ctx, permission, input, now, &result)
	})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

func (provisioner *Provisioner) systemAdmin(ctx context.Context) (userdomain.Permission, error) {
	key, err := userdomain.NewKey(permissions.SystemAdmin)
	if err != nil {
		return userdomain.Permission{}, fmt.Errorf("build %s key: %w", permissions.SystemAdmin, err)
	}
	permission, err := provisioner.permissionReader.ByKey(ctx, key)
	if err != nil {
		return userdomain.Permission{}, fmt.Errorf("load %s permission: %w", permissions.SystemAdmin, err)
	}
	return permission, nil
}

func (provisioner *Provisioner) create(
	ctx context.Context,
	permission userdomain.Permission,
	input *Input,
	now time.Time,
	result *Result,
) error {
	if err := input.Validate(); err != nil {
		return err
	}
	email, err := userdomain.NewEmail(input.Email)
	if err != nil {
		return fmt.Errorf("%w: email", ErrInputInvalid)
	}
	name, err := userdomain.NewPersonName(input.FirstName, "", input.LastName, "")
	if err != nil || !name.HasName() {
		return fmt.Errorf("%w: first and last name", ErrInputInvalid)
	}
	hash, err := provisioner.hasher.Hash(ctx, input.Password)
	if err != nil {
		return fmt.Errorf("hash first admin password: %w", err)
	}

	userID, err := userdomain.NewUserID(provisioner.ids.NewUUID())
	if err != nil {
		return fmt.Errorf("generate first admin id: %w", err)
	}
	user := userdomain.NewUser(userID, email, now)
	user.ChangeName(name, now)
	if err = provisioner.users.Create(ctx, user, hash); err != nil {
		return fmt.Errorf("create first admin: %w", err)
	}

	grant, err := userdomain.NewUserPermission(
		userID,
		permission.ID(),
		enums.PermissionEffectAllow,
		userID,
		now,
	)
	if err != nil {
		return fmt.Errorf("build system.admin grant: %w", err)
	}
	if _, err = provisioner.grants.SetPermission(ctx, grant); err != nil {
		return fmt.Errorf("grant system.admin: %w", err)
	}

	entityID := userID.UUID()
	createdMetadata, err := json.Marshal(map[string]any{
		"email":  email.String(),
		"origin": "initial_bootstrap",
	})
	if err != nil {
		return fmt.Errorf("encode first admin audit metadata: %w", err)
	}
	if err = provisioner.audit.Append(ctx, AuditEvent{
		ID:         provisioner.ids.NewUUID(),
		Action:     "user.created",
		EntityType: "user",
		EntityID:   &entityID,
		Metadata:   createdMetadata,
		CreatedAt:  now,
	}); err != nil {
		return fmt.Errorf("append first admin audit event: %w", err)
	}

	grantMetadata, err := json.Marshal(map[string]any{
		"permission_id":  permission.ID().String(),
		"permission_key": permissions.SystemAdmin,
		"effect":         string(enums.PermissionEffectAllow),
		"origin":         "initial_bootstrap",
	})
	if err != nil {
		return fmt.Errorf("encode first admin grant metadata: %w", err)
	}
	if err = provisioner.audit.Append(ctx, AuditEvent{
		ID:         provisioner.ids.NewUUID(),
		Action:     "user.permission_set",
		EntityType: "user",
		EntityID:   &entityID,
		Metadata:   grantMetadata,
		CreatedAt:  now,
	}); err != nil {
		return fmt.Errorf("append first admin grant audit event: %w", err)
	}

	result.Created = true
	result.UserID = userID.UUID()
	return nil
}
