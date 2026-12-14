// Package firstadmin provisions the initial superadmin of a brand new Comledge
// database. It is safe to run on every API start: when an active direct
// superadmin already exists it performs no writes and never reads the password.
package firstadmin

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"uuid"

	userdomain "github.com/zchelalo/comledge/apps/api/internal/modules/user/domain"
)

const (
	envEmail     = "FIRST_ADMIN_EMAIL"
	envPassword  = "FIRST_ADMIN_PASSWORD"
	envFirstName = "FIRST_ADMIN_FIRST_NAME"
	envLastName  = "FIRST_ADMIN_LAST_NAME"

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
