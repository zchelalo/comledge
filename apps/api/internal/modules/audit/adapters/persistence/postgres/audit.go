package postgres

import (
	"context"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zchelalo/comledge/apps/api/internal/db/pgerrors"
	auditdb "github.com/zchelalo/comledge/apps/api/internal/db/sqlc/audit"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
	"time"
	"uuid"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

type auditQueries interface {
	AppendAuditEvent(context.Context, auditdb.AppendAuditEventParams) error
	ListAuditEventsByEntity(context.Context, auditdb.ListAuditEventsByEntityParams) ([]auditdb.AuditEvent, error)
}
type AuditRepository struct{ q auditQueries }

func NewAuditRepository(db auditdb.DBTX) *AuditRepository {
	return &AuditRepository{q: auditdb.New(tx.NewContextDBTX(db))}
}

var _ ports.AuditStore = (*AuditRepository)(nil)

func (r *AuditRepository) Append(c context.Context, e domain.AuditEvent) error {
	var actor *uuid.UUID
	if e.ActorUserID() != nil {
		x := e.ActorUserID().UUID()
		actor = &x
	}
	err := r.q.AppendAuditEvent(c, auditdb.AppendAuditEventParams{ID: e.ID().UUID(), ActorUserID: actor, Action: e.Action(), EntityType: e.EntityType(), EntityID: e.EntityID(), Metadata: e.Metadata(), CreatedAt: ts(e.CreatedAt())})
	if err != nil {
		return pgerrors.Map("audit.AuditRepository.Append", err)
	}
	return nil
}
func (r *AuditRepository) ListByEntity(c context.Context, t string, id uuid.UUID, cur string, l int32) ([]domain.AuditEvent, string, error) {
	if l <= 0 {
		return nil, "", apperror.ErrInvalidLimit
	}
	var x *uuid.UUID
	if cur != "" {
		v, e := pagination.DecodeCursor(cur)
		if e != nil {
			return nil, "", e
		}
		x = &v
	}
	v, e := r.q.ListAuditEventsByEntity(c, auditdb.ListAuditEventsByEntityParams{EntityType: t, EntityID: &id, CursorID: x, LimitCount: l + 1})
	if e != nil {
		return nil, "", pgerrors.Map("audit.AuditRepository.ListByEntity", e)
	}
	n := ""
	if len(v) > int(l) {
		v = v[:l]
		n = pagination.EncodeCursor(v[len(v)-1].ID)
	}
	o := make([]domain.AuditEvent, 0, len(v))
	for _, a := range v {
		var actor *domain.UserID
		if a.ActorUserID != nil {
			x, e := domain.NewUserID(*a.ActorUserID)
			if e != nil {
				return nil, "", e
			}
			actor = &x
		}
		x, e := domain.NewEventID(a.ID)
		if e != nil {
			return nil, "", e
		}
		if !a.CreatedAt.Valid {
			return nil, "", apperror.ErrMapping
		}
		ev, e := domain.NewAuditEvent(x, actor, a.Action, a.EntityType, a.EntityID, a.Metadata, a.CreatedAt.Time)
		if e != nil {
			return nil, "", e
		}
		o = append(o, ev)
	}
	return o, n, nil
}
