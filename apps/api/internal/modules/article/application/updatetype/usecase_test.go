package updatetype

import (
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

func TestSnapshotTypeContainsAuditFields(t *testing.T) {
	id, _ := domain.NewArticleTypeID(uuid.NewV7())
	value := domain.NewArticleType(id, "guide", "Guide", "description", true, false, true, time.Unix(0, 0))
	snapshot := snapshotType(value)
	if snapshot.Key != "guide" || snapshot.Name != "Guide" || !snapshot.OwnerCanEdit || !snapshot.RequiresPublication {
		t.Fatalf("snapshot = %#v", snapshot)
	}
}
