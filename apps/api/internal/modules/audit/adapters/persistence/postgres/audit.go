package postgres

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	auditdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/audit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

type auditQueries interface {
	AppendAuditEvent(context.Context, auditdb.AppendAuditEventParams) error
	ListAuditEventsByEntity(context.Context, auditdb.ListAuditEventsByEntityParams) ([]auditdb.AuditEvent, error)
	ListAuditEventsByEntityPrevious(
		context.Context,
		auditdb.ListAuditEventsByEntityPreviousParams,
	) ([]auditdb.AuditEvent, error)
}

type AuditRepository struct{ q auditQueries }

func NewAuditRepository(db auditdb.DBTX) *AuditRepository {
	return &AuditRepository{q: auditdb.New(txpostgres.NewContextDBTX(db))}
}

var _ ports.AuditStore = (*AuditRepository)(nil)

func (r *AuditRepository) Append(c context.Context, e domain.AuditEvent) error {
	var actor *uuid.UUID
	if e.ActorUserID() != nil {
		x := e.ActorUserID().UUID()
		actor = &x
	}
	err := r.q.AppendAuditEvent(
		c,
		auditdb.AppendAuditEventParams{
			ID:          e.ID().UUID(),
			ActorUserID: actor,
			Action:      e.Action(),
			EntityType:  e.EntityType(),
			EntityID:    e.EntityID(),
			Metadata:    e.Metadata(),
			CreatedAt:   ts(e.CreatedAt()),
		},
	)
	if err != nil {
		return pgerrors.Map("audit.AuditRepository.Append", err)
	}
	return nil
}

func (r *AuditRepository) ListByEntity(
	c context.Context,
	t string,
	id uuid.UUID,
	cur string,
	l int32,
) ([]domain.AuditEvent, string, string, error) {
	if l <= 0 {
		return nil, "", "", apperror.ErrInvalidLimit
	}
	direction := ""
	var cursorID uuid.UUID
	if cur != "" {
		var e error
		direction, cursorID, e = pagination.DecodeDirected(cur)
		if e != nil {
			return nil, "", "", e
		}
	}
	var v []auditdb.AuditEvent
	var e error
	if direction == pagination.DirectionPrevious {
		v, e = r.q.ListAuditEventsByEntityPrevious(
			c,
			auditdb.ListAuditEventsByEntityPreviousParams{
				EntityType: t,
				EntityID:   &id,
				CursorID:   cursorID,
				LimitCount: l + 1,
			},
		)
	} else {
		var x *uuid.UUID
		if direction == pagination.DirectionNext {
			x = &cursorID
		}
		v, e = r.q.ListAuditEventsByEntity(c, auditdb.ListAuditEventsByEntityParams{
			EntityType: t,
			EntityID:   &id,
			CursorID:   x,
			LimitCount: l + 1,
		})
	}
	if e != nil {
		return nil, "", "", pgerrors.Map("audit.AuditRepository.ListByEntity", e)
	}
	more := len(v) > int(l)
	if more {
		v = v[:l]
	}
	if direction == pagination.DirectionPrevious {
		reverseAuditEvents(v)
	}
	next, prev := auditCursors(v, direction, more)
	o := make([]domain.AuditEvent, 0, len(v))
	for _, a := range v {
		var actor *domain.UserID
		if a.ActorUserID != nil {
			x, e := domain.NewUserID(*a.ActorUserID)
			if e != nil {
				return nil, "", "", apperror.ErrMapping.At("audit.AuditRepository.ListByEntity").Because(e)
			}
			actor = &x
		}
		x, e := domain.NewEventID(a.ID)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("audit.AuditRepository.ListByEntity").Because(e)
		}
		if !a.CreatedAt.Valid {
			return nil, "", "", apperror.ErrMapping.At("audit.AuditRepository.ListByEntity")
		}
		ev, e := domain.NewAuditEvent(
			x,
			actor,
			a.Action,
			a.EntityType,
			a.EntityID,
			a.Metadata,
			a.CreatedAt.Time,
		)
		if e != nil {
			return nil, "", "", apperror.ErrMapping.At("audit.AuditRepository.ListByEntity").Because(e)
		}
		o = append(o, ev)
	}
	return o, next, prev, nil
}

func auditCursors(rows []auditdb.AuditEvent, direction string, more bool) (string, string) {
	if len(rows) == 0 {
		return "", ""
	}
	next, prev := "", ""
	if direction == pagination.DirectionNext {
		prev = pagination.EncodeDirected(pagination.DirectionPrevious, rows[0].ID)
		if more {
			next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
		}
	} else if direction == pagination.DirectionPrevious {
		next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
		if more {
			prev = pagination.EncodeDirected(pagination.DirectionPrevious, rows[0].ID)
		}
	} else if more {
		next = pagination.EncodeDirected(pagination.DirectionNext, rows[len(rows)-1].ID)
	}
	return next, prev
}

func reverseAuditEvents(rows []auditdb.AuditEvent) {
	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
}
