// Package firstadmin provisions the initial superadmin of a brand new Comledge
// database. It is safe to run on every API start: when an active direct
// superadmin already exists it performs no writes and never reads the password.
package firstadmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	userdomain "github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
	"uuid"
)

const (
	envEmail     = "FIRST_ADMIN_EMAIL"
	envPassword  = "FIRST_ADMIN_PASSWORD"
	envFirstName = "FIRST_ADMIN_FIRST_NAME"
	envLastName  = "FIRST_ADMIN_LAST_NAME"

	systemAdminKey = "system.admin"

	minPasswordLength = 12
)

var (
	ErrEnvFileMissing            = errors.New("first admin env file is missing")
	ErrEnvFileInvalid            = errors.New("first admin env file is invalid")
	ErrInputInvalid              = errors.New("first admin input is invalid")
	ErrDatabaseEmptyWithoutInput = errors.New("database has no users and no first admin input is available")
	ErrDatabaseWithoutSuperadmin = errors.New("database has users but no active superadmin; manual recovery is required")
)

// Input holds the initial superadmin credentials read from the provisioning file.
type Input struct {
	Email     string
	Password  string
	FirstName string
	LastName  string
}

// Result reports whether a superadmin was created by this run.
type Result struct {
	Created bool
	UserID  uuid.UUID
}

// LoadFile parses a dotenv-style file without executing shell code. A missing
// file is reported as ErrEnvFileMissing so callers can distinguish "already
// provisioned" from "misconfigured".
func LoadFile(path string) (Input, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Input{}, ErrEnvFileMissing
	}
	if err != nil {
		return Input{}, fmt.Errorf("read first admin env file: %w", err)
	}

	values := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			return Input{}, fmt.Errorf("%w: malformed line", ErrEnvFileInvalid)
		}
		values[strings.TrimSpace(key)] = trimQuotes(strings.TrimSpace(value))
	}

	input := Input{
		Email:     values[envEmail],
		Password:  values[envPassword],
		FirstName: values[envFirstName],
		LastName:  values[envLastName],
	}
	if input.Email == "" || input.Password == "" || input.FirstName == "" || input.LastName == "" {
		return Input{}, fmt.Errorf(
			"%w: %s, %s, %s and %s are required",
			ErrEnvFileInvalid,
			envEmail,
			envPassword,
			envFirstName,
			envLastName,
		)
	}

	return input, nil
}

func trimQuotes(value string) string {
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') ||
			(value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
}

// Validate applies the same email and name rules as the application.
func (input Input) Validate() error {
	if _, err := userdomain.NewEmail(input.Email); err != nil {
		return fmt.Errorf("%w: email", ErrInputInvalid)
	}
	name, err := userdomain.NewPersonName(input.FirstName, "", input.LastName, "")
	if err != nil || !name.HasName() {
		return fmt.Errorf("%w: first and last name", ErrInputInvalid)
	}
	if len(input.Password) < minPasswordLength {
		return fmt.Errorf("%w: password must be at least %d characters", ErrInputInvalid, minPasswordLength)
	}
	return nil
}

type action int

const (
	actionCreate action = iota
	actionNoop
	actionRecover
)

func classify(userCount int64, activeSuperadmins int64) (action, error) {
	if activeSuperadmins > 0 {
		return actionNoop, nil
	}
	if userCount > 0 {
		return actionRecover, ErrDatabaseWithoutSuperadmin
	}
	return actionCreate, nil
}

// Provision creates the initial superadmin in a single transaction. The
// system.admin permission row is locked to serialize concurrent attempts. When
// the database already has an active direct superadmin it commits no changes.
func Provision(
	ctx context.Context,
	pool *pgxpool.Pool,
	input *Input,
	hasher password.Hasher,
) (Result, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("begin first admin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var permissionID uuid.UUID
	if err = tx.QueryRow(
		ctx,
		`SELECT id FROM permissions WHERE key = $1 FOR UPDATE`,
		systemAdminKey,
	).Scan(&permissionID); err != nil {
		return Result{}, fmt.Errorf("lock %s permission: %w", systemAdminKey, err)
	}

	var userCount int64
	if err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return Result{}, fmt.Errorf("count users: %w", err)
	}

	var activeSuperadmins int64
	if err = tx.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM user_permissions up
		 JOIN users u ON u.id = up.user_id
		 WHERE up.permission_id = $1
		   AND up.effect = 'allow'
		   AND u.deleted_at IS NULL`,
		permissionID,
	).Scan(&activeSuperadmins); err != nil {
		return Result{}, fmt.Errorf("count active superadmins: %w", err)
	}

	decision, err := classify(userCount, activeSuperadmins)
	if err != nil {
		return Result{}, err
	}
	if decision == actionNoop {
		if err = tx.Commit(ctx); err != nil {
			return Result{}, fmt.Errorf("commit no-op first admin transaction: %w", err)
		}
		return Result{Created: false}, nil
	}
	if input == nil {
		return Result{}, ErrDatabaseEmptyWithoutInput
	}
	if err = input.Validate(); err != nil {
		return Result{}, err
	}

	email, _ := userdomain.NewEmail(input.Email)
	hash, err := hasher.Hash(ctx, input.Password)
	if err != nil {
		return Result{}, fmt.Errorf("hash first admin password: %w", err)
	}

	userID := uuid.NewV7()
	if _, err = tx.Exec(
		ctx,
		`INSERT INTO users (id, email, password_hash, first_name, first_last_name)
		 VALUES ($1, $2, $3, $4, $5)`,
		userID,
		email.String(),
		hash,
		strings.TrimSpace(input.FirstName),
		strings.TrimSpace(input.LastName),
	); err != nil {
		return Result{}, fmt.Errorf("insert first admin: %w", err)
	}

	if _, err = tx.Exec(
		ctx,
		`INSERT INTO user_permissions (user_id, permission_id, effect, granted_by)
		 VALUES ($1, $2, $3, $1)`,
		userID,
		permissionID,
		enums.PermissionEffectAllow,
	); err != nil {
		return Result{}, fmt.Errorf("grant system.admin: %w", err)
	}

	createdMetadata, err := json.Marshal(map[string]any{
		"email":  email.String(),
		"origin": "initial_bootstrap",
	})
	if err != nil {
		return Result{}, fmt.Errorf("encode first admin audit metadata: %w", err)
	}
	if _, err = tx.Exec(
		ctx,
		`INSERT INTO audit_events (id, actor_user_id, action, entity_type, entity_id, metadata, created_at)
		 VALUES ($1, NULL, 'user.created', 'user', $2, $3::jsonb, now())`,
		uuid.NewV7(),
		userID,
		string(createdMetadata),
	); err != nil {
		return Result{}, fmt.Errorf("append first admin audit event: %w", err)
	}

	grantMetadata, err := json.Marshal(map[string]any{
		"permission_id":  permissionID.String(),
		"permission_key": systemAdminKey,
		"effect":         "allow",
		"origin":         "initial_bootstrap",
	})
	if err != nil {
		return Result{}, fmt.Errorf("encode first admin grant metadata: %w", err)
	}
	if _, err = tx.Exec(
		ctx,
		`INSERT INTO audit_events (id, actor_user_id, action, entity_type, entity_id, metadata, created_at)
		 VALUES ($1, NULL, 'user.permission_set', 'user', $2, $3::jsonb, now())`,
		uuid.NewV7(),
		userID,
		string(grantMetadata),
	); err != nil {
		return Result{}, fmt.Errorf("append first admin grant audit event: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit first admin transaction: %w", err)
	}
	return Result{Created: true, UserID: userID}, nil
}
