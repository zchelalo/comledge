package contribute

import (
	"context"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
)

type Appender struct {
	next         ports.AuditAppender
	contributors ports.ContributorStore
}

func New(next ports.AuditAppender, contributors ports.ContributorStore) *Appender {
	return &Appender{next: next, contributors: contributors}
}

var _ ports.AuditAppender = (*Appender)(nil)

func (appender *Appender) Append(ctx context.Context, event ports.AuditEvent) error {
	if contributesContent(event.Action) && event.EntityID != nil {
		articleID, err := domain.NewArticleID(*event.EntityID)
		if err != nil {
			return err
		}
		if err = appender.contributors.Upsert(ctx, articleID, event.ActorID, event.CreatedAt); err != nil {
			return err
		}
	}
	return appender.next.Append(ctx, event)
}

func contributesContent(action string) bool {
	switch action {
	case "article.created", "article.edited", "article.published":
		return true
	default:
		return false
	}
}
