package firstadmin

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeEnvFile(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "first-admin.env")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}
	return path
}

func TestLoadFileParsesValues(t *testing.T) {
	t.Parallel()

	path := writeEnvFile(t, `
# comment
FIRST_ADMIN_EMAIL = admin@coen.mx
FIRST_ADMIN_PASSWORD="a long enough password"
FIRST_ADMIN_FIRST_NAME='Ada'
FIRST_ADMIN_LAST_NAME=Lovelace
`)

	input, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	if input.Email != "admin@coen.mx" {
		t.Fatalf("email = %q", input.Email)
	}
	if input.Password != "a long enough password" {
		t.Fatalf("password was not unquoted")
	}
	if input.FirstName != "Ada" || input.LastName != "Lovelace" {
		t.Fatalf("names = %q %q", input.FirstName, input.LastName)
	}
}

func TestLoadFileMissingFile(t *testing.T) {
	t.Parallel()

	_, err := LoadFile(filepath.Join(t.TempDir(), "absent.env"))
	if !errors.Is(err, ErrEnvFileMissing) {
		t.Fatalf("error = %v, want ErrEnvFileMissing", err)
	}
}

func TestLoadFileMissingKey(t *testing.T) {
	t.Parallel()

	path := writeEnvFile(t, "FIRST_ADMIN_EMAIL=admin@coen.mx\n")
	if _, err := LoadFile(path); !errors.Is(err, ErrEnvFileInvalid) {
		t.Fatalf("error = %v, want ErrEnvFileInvalid", err)
	}
}

func TestInputValidate(t *testing.T) {
	t.Parallel()

	valid := Input{
		Email:     "admin@coen.mx",
		Password:  "correct horse battery",
		FirstName: "Ada",
		LastName:  "Lovelace",
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}

	tests := []struct {
		name  string
		input Input
	}{
		{
			name:  "invalid email",
			input: Input{Email: "not-an-email", Password: valid.Password, FirstName: "Ada", LastName: "Lovelace"},
		},
		{
			name:  "missing last name",
			input: Input{Email: valid.Email, Password: valid.Password, FirstName: "Ada", LastName: ""},
		},
		{
			name:  "short password",
			input: Input{Email: valid.Email, Password: "short", FirstName: "Ada", LastName: "Lovelace"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if err := test.input.Validate(); !errors.Is(err, ErrInputInvalid) {
				t.Fatalf("error = %v, want ErrInputInvalid", err)
			}
		})
	}
}

func TestClassify(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		userCount        int64
		activeSuperadmin int64
		want             action
		wantErr          error
	}{
		{
			name: "empty database creates",
			want: actionCreate,
		},
		{
			name:             "existing superadmin is a no-op",
			userCount:        3,
			activeSuperadmin: 1,
			want:             actionNoop,
		},
		{
			name:      "users without superadmin require recovery",
			userCount: 2,
			want:      actionRecover,
			wantErr:   ErrDatabaseWithoutSuperadmin,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := classify(test.userCount, test.activeSuperadmin)
			if got != test.want {
				t.Fatalf("action = %v, want %v", got, test.want)
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
		})
	}
}
