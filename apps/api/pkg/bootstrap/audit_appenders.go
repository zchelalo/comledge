package bootstrap

import (
	"context"
	"encoding/json"
	"time"
	"uuid"

	articleports "github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	auditdomain "github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	auditports "github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	authports "github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
	userports "github.com/zchelalo/comledge/apps/api/internal/modules/user/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

type AuthAuditAppender struct {
	store auditports.AuditStore
	ids   idgen.Generator
}

func NewAuthAuditAppender(store auditports.AuditStore, ids idgen.Generator) *AuthAuditAppender {
	return &AuthAuditAppender{store: store, ids: ids}
}

var _ authports.AuditAppender = (*AuthAuditAppender)(nil)

func (appender *AuthAuditAppender) Append(ctx context.Context, event authports.AuditEvent) error {
	return appendAudit(
		ctx,
		appender.store,
		appender.ids,
		event.ActorID,
		event.Action,
		event.EntityType,
		event.EntityID,
		event.Metadata,
		event.CreatedAt,
	)
}

type UserAuditAppender struct {
	store auditports.AuditStore
	ids   idgen.Generator
}

func NewUserAuditAppender(store auditports.AuditStore, ids idgen.Generator) *UserAuditAppender {
	return &UserAuditAppender{store: store, ids: ids}
}

var _ userports.AuditAppender = (*UserAuditAppender)(nil)

func (appender *UserAuditAppender) Append(ctx context.Context, event userports.AuditEvent) error {
	return appendAudit(
		ctx,
		appender.store,
		appender.ids,
		event.ActorID,
		event.Action,
		event.EntityType,
		event.EntityID,
		event.Metadata,
		event.CreatedAt,
	)
}

type ArticleAuditAppender struct {
	store auditports.AuditStore
	ids   idgen.Generator
}

func NewArticleAuditAppender(store auditports.AuditStore, ids idgen.Generator) *ArticleAuditAppender {
	return &ArticleAuditAppender{store: store, ids: ids}
}

var _ articleports.AuditAppender = (*ArticleAuditAppender)(nil)

func (appender *ArticleAuditAppender) Append(ctx context.Context, event articleports.AuditEvent) error {
	return appendAudit(
		ctx,
		appender.store,
		appender.ids,
		event.ActorID.UUID(),
		event.Action,
		event.EntityType,
		event.EntityID,
		event.Metadata,
		event.CreatedAt,
	)
}

func appendAudit(
	ctx context.Context,
	store auditports.AuditStore,
	ids idgen.Generator,
	actorID uuid.UUID,
	action, entityType string,
	entityID *uuid.UUID,
	metadata json.RawMessage,
	createdAt time.Time,
) error {
	eventID, err := auditdomain.NewEventID(ids.NewUUID())
	if err != nil {
		return apperror.ErrMapping.At("bootstrap.appendAudit.event_id").Because(err)
	}
	var actor *auditdomain.UserID
	if actorID != uuid.Nil() {
		value, err := auditdomain.NewUserID(actorID)
		if err != nil {
			return apperror.ErrMapping.At("bootstrap.appendAudit.actor_id").Because(err)
		}
		actor = &value
	}
	event, err := auditdomain.NewAuditEvent(eventID, actor, action, entityType, entityID, metadata, createdAt)
	if err != nil {
		return apperror.ErrMapping.At("bootstrap.appendAudit.event").Because(err)
	}
	return store.Append(ctx, event)
}
