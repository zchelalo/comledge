package catalog

import (
	"context"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/permissions"
	"go.uber.org/zap"
)

type UseCase struct {
	catalog    ports.CatalogStore
	authorizer *authorize.Checker
	audit      ports.AuditAppender
	tx         tx.Manager
	ids        idgen.Generator
	clock      clock.Clock
}

type typeSnapshot struct {
	Key                       string `json:"key"`
	Name                      string `json:"name"`
	Description               string `json:"description"`
	OwnerCanEdit              bool   `json:"owner_can_edit"`
	OwnerCanManagePermissions bool   `json:"owner_can_manage_permissions"`
	RequiresPublication       bool   `json:"requires_publication"`
}

type levelSnapshot struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

func snapshotType(value domain.ArticleType) typeSnapshot {
	return typeSnapshot{Key: value.Key(), Name: value.Name(), Description: value.Description(), OwnerCanEdit: value.OwnerCanEdit(), OwnerCanManagePermissions: value.OwnerCanManagePermissions(), RequiresPublication: value.RequiresPublication()}
}

func snapshotLevel(value domain.ArticleLevel) levelSnapshot {
	return levelSnapshot{Key: value.Key(), Name: value.Name(), Description: value.Description(), SortOrder: value.SortOrder()}
}

func New(catalogStore ports.CatalogStore, authorizer *authorize.Checker, audit ports.AuditAppender, transactions tx.Manager, ids idgen.Generator, clock clock.Clock) *UseCase {
	return &UseCase{catalog: catalogStore, authorizer: authorizer, audit: audit, tx: transactions, ids: ids, clock: clock}
}

func (uc *UseCase) CreateType(ctx context.Context, cmd TypeCommand) (domain.ArticleType, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleType{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleTypeManage); err != nil {
		return domain.ArticleType{}, err
	}
	id, err := domain.NewArticleTypeID(uc.ids.NewUUID())
	if err != nil {
		return domain.ArticleType{}, err
	}
	now := uc.clock.Now()
	value := domain.NewArticleType(id, cmd.Key, cmd.Name, cmd.Description, cmd.OwnerCanEdit, cmd.OwnerCanManagePermissions, cmd.RequiresPublication, now)
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		if err := uc.catalog.CreateArticleType(ctx, value); err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_type.created", EntityType: "article_type", EntityID: ptr(id.UUID()), CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to create article type", zap.String("stage", "create_article_type"), zap.Error(err))
		return domain.ArticleType{}, err
	}
	log.Info("article type created", zap.String("stage", "create_article_type_complete"), zap.String("actor_id", actor.String()), zap.String("article_type_id", id.String()))
	return value, err
}

func (uc *UseCase) UpdateType(ctx context.Context, cmd TypeCommand) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	typeID, err := domain.NewArticleTypeID(cmd.TypeID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleTypeManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		value, err := uc.catalog.ArticleTypeByIDForUpdate(ctx, typeID)
		if err != nil {
			return err
		}
		before, err := json.Marshal(snapshotType(value))
		if err != nil {
			return err
		}
		value.Change(cmd.Key, cmd.Name, cmd.Description, cmd.OwnerCanEdit, cmd.OwnerCanManagePermissions, cmd.RequiresPublication, now)
		if err := uc.catalog.UpdateArticleType(ctx, value); err != nil {
			return err
		}
		after, err := json.Marshal(snapshotType(value))
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_type.updated", EntityType: "article_type", EntityID: ptr(typeID.UUID()), Metadata: metadata, CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to update article type", zap.String("stage", "update_article_type"), zap.String("article_type_id", typeID.String()), zap.Error(err))
		return err
	}
	log.Info("article type updated", zap.String("stage", "update_article_type_complete"), zap.String("actor_id", actor.String()), zap.String("article_type_id", typeID.String()))
	return nil
}

func (uc *UseCase) CreateLevel(ctx context.Context, cmd LevelCommand) (domain.ArticleLevel, error) {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return domain.ArticleLevel{}, err
	}
	id, err := domain.NewArticleLevelID(uc.ids.NewUUID())
	if err != nil {
		return domain.ArticleLevel{}, err
	}
	now := uc.clock.Now()
	value := domain.NewArticleLevel(id, cmd.Key, cmd.Name, cmd.Description, cmd.SortOrder, now)
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		if err := uc.catalog.CreateArticleLevel(ctx, value); err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_level.created", EntityType: "article_level", EntityID: ptr(id.UUID()), CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to create article level", zap.String("stage", "create_article_level"), zap.Error(err))
		return domain.ArticleLevel{}, err
	}
	log.Info("article level created", zap.String("stage", "create_article_level_complete"), zap.String("actor_id", actor.String()), zap.String("article_level_id", id.String()))
	return value, err
}

func (uc *UseCase) UpdateLevel(ctx context.Context, cmd LevelCommand) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	levelID, err := domain.NewArticleLevelID(cmd.LevelID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, permissions.ArticleLevelManage); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		value, err := uc.catalog.ArticleLevelByIDForUpdate(ctx, levelID)
		if err != nil {
			return err
		}
		before, err := json.Marshal(snapshotLevel(value))
		if err != nil {
			return err
		}
		value.Change(cmd.Key, cmd.Name, cmd.Description, cmd.SortOrder, now)
		if err := uc.catalog.UpdateArticleLevel(ctx, value); err != nil {
			return err
		}
		after, err := json.Marshal(snapshotLevel(value))
		if err != nil {
			return err
		}
		metadata, err := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
		if err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_level.updated", EntityType: "article_level", EntityID: ptr(levelID.UUID()), Metadata: metadata, CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to update article level", zap.String("stage", "update_article_level"), zap.String("article_level_id", levelID.String()), zap.Error(err))
		return err
	}
	log.Info("article level updated", zap.String("stage", "update_article_level_complete"), zap.String("actor_id", actor.String()), zap.String("article_level_id", levelID.String()))
	return nil
}

func (uc *UseCase) DeleteType(ctx context.Context, cmd DeleteCommand) error {
	return uc.deleteTypeOrLevel(ctx, cmd, true)
}

func (uc *UseCase) DeleteLevel(ctx context.Context, cmd DeleteCommand) error {
	return uc.deleteTypeOrLevel(ctx, cmd, false)
}

func (uc *UseCase) deleteTypeOrLevel(ctx context.Context, cmd DeleteCommand, isType bool) error {
	log := middleware.LoggerFrom(ctx)
	actor, err := domain.NewUserID(cmd.ActorID)
	if err != nil {
		return err
	}
	if err := uc.authorizer.CheckGlobal(ctx, actor, map[bool]string{true: permissions.ArticleTypeManage, false: permissions.ArticleLevelManage}[isType]); err != nil {
		return err
	}
	now := uc.clock.Now()
	err = uc.tx.Within(ctx, func(ctx context.Context) error {
		if isType {
			id, err := domain.NewArticleTypeID(cmd.CatalogID)
			if err != nil {
				return err
			}
			value, err := uc.catalog.ArticleTypeByIDForUpdate(ctx, id)
			if err != nil {
				return err
			}
			value.SoftDelete(now)
			if err := uc.catalog.UpdateArticleType(ctx, value); err != nil {
				return err
			}
			return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_type.deleted", EntityType: "article_type", EntityID: ptr(id.UUID()), CreatedAt: now})
		}
		id, err := domain.NewArticleLevelID(cmd.CatalogID)
		if err != nil {
			return err
		}
		value, err := uc.catalog.ArticleLevelByIDForUpdate(ctx, id)
		if err != nil {
			return err
		}
		value.SoftDelete(now)
		if err := uc.catalog.UpdateArticleLevel(ctx, value); err != nil {
			return err
		}
		return uc.audit.Append(ctx, ports.AuditEvent{ActorID: actor, Action: "article_level.deleted", EntityType: "article_level", EntityID: ptr(id.UUID()), CreatedAt: now})
	})
	if err != nil {
		log.Error("failed to delete catalog", zap.String("stage", "delete_catalog"), zap.Error(err))
	}
	return err
}

func ptr(value uuid.UUID) *uuid.UUID { return &value }
