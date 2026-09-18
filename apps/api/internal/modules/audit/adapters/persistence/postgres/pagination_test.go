package postgres

import (
	"testing"
	"uuid"

	auditdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/audit"
)

func TestShortAuditPageDoesNotReturnCursors(t *testing.T) {
	next, prev := auditCursors([]auditdb.AuditEvent{{ID: uuid.NewV7()}}, "", false)
	if next != "" || prev != "" {
		t.Fatalf("cursors = (%q, %q)", next, prev)
	}
}
