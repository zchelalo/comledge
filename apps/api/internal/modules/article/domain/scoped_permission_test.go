package domain

import (
	"testing"
	"time"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

func TestScopedPermissionRejectsInvalidEffect(t *testing.T) {
	_, err := NewUserTypePermission(
		UserID{},
		ArticleTypeID{},
		PermissionID{},
		enums.PermissionEffect("invalid"),
		UserID{},
		time.Now(),
	)
	if err != ErrInvalidPermissionEffect {
		t.Fatalf("NewUserTypePermission() error = %v, want %v", err, ErrInvalidPermissionEffect)
	}
}
