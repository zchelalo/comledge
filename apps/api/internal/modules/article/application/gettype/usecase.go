package gettype

import (
	"context"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
)

type Command struct{ ActorID, TypeID uuid.UUID }

type UseCase struct {
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
}

func New(catalog ports.CatalogStore, authorizer *authorize.Checker) *UseCase {
	return &UseCase{catalog: catalog, authorizer: authorizer}
}

func (uc *UseCase) Execute(ctx context.Context, cmd Command) (domain.ArticleType, error) {
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleType{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleTypeManage); err != nil {
		return domain.ArticleType{}, err
	}
	id, err := domain.NewArticleTypeID(cmd.TypeID)
	if err != nil {
		return domain.ArticleType{}, err
	}
	return uc.catalog.ArticleTypeByID(ctx, id)
}
