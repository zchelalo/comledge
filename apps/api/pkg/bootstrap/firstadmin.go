package bootstrap

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zchelalo/comledge/apps/api/internal/firstadmin"
	auditpg "github.com/zchelalo/comledge/apps/api/internal/modules/audit/adapters/persistence/postgres"
	auditdomain "github.com/zchelalo/comledge/apps/api/internal/modules/audit/domain"
	auditports "github.com/zchelalo/comledge/apps/api/internal/modules/audit/ports"
	userpg "github.com/zchelalo/comledge/apps/api/internal/modules/user/adapters/persistence/postgres"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/crypto/password"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	txpostgres "github.com/zchelalo/comledge/apps/api/internal/shared/tx/postgres"
)

// NewFirstAdminProvisioner composes the initial-superadmin use case from the
// module adapters, so provisioning keeps using the owning SQL and typed errors
// without living in a business module.
func NewFirstAdminProvisioner(db *pgxpool.Pool) *firstadmin.Provisioner {
	grants := userpg.NewGrantRepository(db)
	return firstadmin.New(
		userpg.NewPermissionRepository(db),
		userpg.NewUserRepository(db),
		grants,
		grants,
		firstAdminAudit{store: auditpg.NewAuditRepository(db)},
		txpostgres.NewPostgresManager(db),
		password.NewBcryptHasher(12),
		idgen.UUIDGenerator{},
		clock.SystemClock{},
	)
}

type firstAdminAudit struct {
	store auditports.AuditStore
}

func (appender firstAdminAudit) Append(ctx context.Context, event firstadmin.AuditEvent) error {
	id, err := auditdomain.NewEventID(event.ID)
	if err != nil {
		return err
	}
	auditEvent, err := auditdomain.NewAuditEvent(
		id,
		nil,
		event.Action,
		event.EntityType,
		event.EntityID,
		event.Metadata,
		event.CreatedAt,
	)
	if err != nil {
		return err
	}
	return appender.store.Append(ctx, auditEvent)
}
