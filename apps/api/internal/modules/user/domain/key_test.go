package domain

import "testing"

func TestNewRoleKey(t *testing.T) {
	t.Parallel()

	valid := []string{"editor", "content-editor", "role.manage", "ROLE_1"}
	for _, value := range valid {
		value := value
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			key, err := NewRoleKey(value)
			if err != nil {
				t.Fatalf("NewRoleKey(%q) returned error: %v", value, err)
			}
			if key.String() != value {
				t.Fatalf("NewRoleKey(%q) = %q", value, key.String())
			}
		})
	}

	invalid := []string{"", "new", "NEW", "content editor", "content/editor"}
	for _, value := range invalid {
		value := value
		t.Run("invalid_"+value, func(t *testing.T) {
			t.Parallel()
			if _, err := NewRoleKey(value); err == nil {
				t.Fatalf("NewRoleKey(%q) returned no error", value)
			}
		})
	}
}
