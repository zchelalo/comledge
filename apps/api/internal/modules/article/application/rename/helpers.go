package rename

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/pkg/enums"
)

func (uc *UseCase) lockEditableVersion(
	ctx context.Context,
	article domain.Article,
) (domain.Version, bool, error) {
	if draftID := article.DraftVersionID(); draftID != nil {
		version, err := uc.versions.ByIDForUpdate(ctx, *draftID)
		return version, true, err
	}
	publishedID := article.PublishedVersionID()
	if publishedID == nil {
		return domain.Version{}, false, errVersionConflict
	}
	version, err := uc.versions.ByIDForUpdate(ctx, *publishedID)
	return version, false, err
}

func (uc *UseCase) createDraftFrom(
	ctx context.Context,
	article *domain.Article,
	published domain.Version,
	title domain.Title,
	actor domain.UserID,
	now time.Time,
) (domain.Version, bool, error) {
	number, err := uc.versions.NextVersionNumber(ctx, article.ID())
	if err != nil {
		return domain.Version{}, false, err
	}
	versionID, err := domain.NewVersionID(uc.ids.NewUUID())
	if err != nil {
		return domain.Version{}, false, err
	}
	version, err := domain.NewVersion(
		versionID,
		article.ID(),
		number,
		title,
		published.ContentJSON(),
		published.ContentText(),
		enums.ArticleVersionStatusDraft,
		actor,
		actor,
		now,
	)
	if err != nil {
		return domain.Version{}, false, err
	}
	if err = article.SetDraftVersion(versionID, now); err != nil {
		return domain.Version{}, false, err
	}
	if err = uc.versions.Create(ctx, version); err != nil {
		return domain.Version{}, false, err
	}
	return version, true, nil
}
