package domain

import (
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

func TestNewUserPermissionRejectsInvalidEffect(t *testing.T) {
	userID := UserID{value: uuid.Nil()}
	permissionID := PermissionID{value: uuid.Nil()}
	_, err := NewUserPermission(userID, permissionID, enums.PermissionEffect("invalid"), userID, time.Now())
	if err != ErrInvalidPermissionEffect {
		t.Fatalf("NewUserPermission() error = %v, want %v", err, ErrInvalidPermissionEffect)
	}
}
