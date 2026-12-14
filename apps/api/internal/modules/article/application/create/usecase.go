package create

import (
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/authorize"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/ports"
	"github.com/zchelalo/comledge/apps/api/internal/shared/clock"
	"github.com/zchelalo/comledge/apps/api/internal/shared/idgen"
	"github.com/zchelalo/comledge/apps/api/internal/shared/tx"
	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

var ErrIdempotencyConflict = apperror.New(
	apperror.Conflict,
	"idempotency_conflict",
	"the idempotency key was reused with a different request body",
)

var ErrInvalidIdempotencyKey = apperror.New(
	apperror.InvalidArgument,
	"invalid_idempotency_key",
	"the idempotency key must be a UUID",
)

// ErrIdempotencyResultUnavailable is returned for attempts persisted before the
// immutable result snapshot existed. Returning the current, mutable version as
// if it were the original response could overwrite another editor's work, so the
// replay is refused and the client must check the article manually.
var ErrIdempotencyResultUnavailable = apperror.New(
	apperror.Conflict,
	"idempotency_result_unavailable",
	"the original creation response is not available for this idempotency key",
)

type UseCase struct {
	articles     ports.ArticleStore
	versions     ports.VersionStore
	types        ports.CatalogStore
	sections     ports.SectionStore
	attempts     ports.CreationAttemptStore
	authorizer   *authorize.Checker
	ids          idgen.Generator
	clock        clock.Clock
	audit        ports.AuditAppender
	transactions tx.Manager
}

func New(
	articles ports.ArticleStore,
	versions ports.VersionStore,
	types ports.CatalogStore,
	sections ports.SectionStore,
	attempts ports.CreationAttemptStore,
	authorizer *authorize.Checker,
	audit ports.AuditAppender,
	transactions tx.Manager,
	ids idgen.Generator,
	clock clock.Clock,
) *UseCase {
	return &UseCase{
		articles:     articles,
		versions:     versions,
		types:        types,
		sections:     sections,
		attempts:     attempts,
		authorizer:   authorizer,
		audit:        audit,
		transactions: transactions,
		ids:          ids,
		clock:        clock,
	}
}

type Result struct {
	Article domain.Article
	Version domain.Version
}
