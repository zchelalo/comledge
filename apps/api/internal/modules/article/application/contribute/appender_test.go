package contribute

import (
	"context"
	"testing"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"uuid"
)

type auditAppender struct{ events int }

func (appender *auditAppender) Append(context.Context, ports.AuditEvent) error {
	appender.events++
	return nil
}

type contributorStore struct {
	ports.ContributorStore
	articleID     domain.ArticleID
	userID        domain.UserID
	contributedAt time.Time
	calls         int
}

func (store *contributorStore) Upsert(
	_ context.Context,
	articleID domain.ArticleID,
	userID domain.UserID,
	contributedAt time.Time,
) error {
	store.articleID = articleID
	store.userID = userID
	store.contributedAt = contributedAt
	store.calls++
	return nil
}

func TestAppendTracksContentContributors(t *testing.T) {
	articleID, _ := domain.NewArticleID(uuid.NewV7())
	userID, _ := domain.NewUserID(uuid.NewV7())
	now := time.Now().UTC()
	entityID := articleID.UUID()
	store := &contributorStore{}
	next := &auditAppender{}
	appender := New(next, store)

	for _, action := range []string{"article.created", "article.edited", "article.published"} {
		if err := appender.Append(context.Background(), ports.AuditEvent{
			ActorID:    userID,
			Action:     action,
			EntityType: "article",
			EntityID:   &entityID,
			CreatedAt:  now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if store.calls != 3 || next.events != 3 || store.articleID != articleID || store.userID != userID || !store.contributedAt.Equal(now) {
		t.Fatalf("store=%#v audit=%d", store, next.events)
	}
}

func TestAppendIgnoresNonContentEvents(t *testing.T) {
	store := &contributorStore{}
	next := &auditAppender{}
	appender := New(next, store)
	if err := appender.Append(context.Background(), ports.AuditEvent{Action: "article.file_uploaded"}); err != nil {
		t.Fatal(err)
	}
	if store.calls != 0 || next.events != 1 {
		t.Fatalf("contributor calls=%d audit=%d", store.calls, next.events)
	}
}
