package postgres

import (
	"testing"

	userdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/user"
	"uuid"
)

func TestShortFirstPagesDoNotReturnCursors(t *testing.T) {
	id := uuid.NewV7()
	if next, prev := userCursors([]userdb.ListUsersRow{{ID: id}}, "", false); next != "" || prev != "" {
		t.Fatalf("user cursors = (%q, %q)", next, prev)
	}
	if next, prev := roleCursors([]userdb.Role{{ID: id}}, "", false); next != "" || prev != "" {
		t.Fatalf("role cursors = (%q, %q)", next, prev)
	}
	if next, prev := permissionCursors([]userdb.Permission{{ID: id}}, "", false); next != "" || prev != "" {
		t.Fatalf("permission cursors = (%q, %q)", next, prev)
	}
}
