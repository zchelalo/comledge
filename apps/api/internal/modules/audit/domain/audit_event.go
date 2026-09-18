package domain

import (
	"encoding/json"
	"strings"
	"time"
	"uuid"
)

type AuditEvent struct {
	id          EventID
	actorUserID *UserID
	action      string
	entityType  string
	entityID    *uuid.UUID
	metadata    json.RawMessage
	createdAt   time.Time
}

func NewAuditEvent(
	id EventID,
	actorUserID *UserID,
	action, entityType string,
	entityID *uuid.UUID,
	metadata json.RawMessage,
	createdAt time.Time,
) (AuditEvent, error) {
	if strings.TrimSpace(action) == "" {
		return AuditEvent{}, ErrInvalidAction
	}
	if strings.TrimSpace(entityType) == "" {
		return AuditEvent{}, ErrInvalidEntityType
	}
	return AuditEvent{
		id:          id,
		actorUserID: actorUserID,
		action:      action,
		entityType:  entityType,
		entityID:    entityID,
		metadata:    metadata,
		createdAt:   createdAt,
	}, nil
}

func (event AuditEvent) ID() EventID               { return event.id }
func (event AuditEvent) ActorUserID() *UserID      { return event.actorUserID }
func (event AuditEvent) Action() string            { return event.action }
func (event AuditEvent) EntityType() string        { return event.entityType }
func (event AuditEvent) EntityID() *uuid.UUID      { return event.entityID }
func (event AuditEvent) Metadata() json.RawMessage { return event.metadata }
func (event AuditEvent) CreatedAt() time.Time      { return event.createdAt }
