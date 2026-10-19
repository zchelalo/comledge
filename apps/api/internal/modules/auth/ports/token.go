package ports

import (
	"context"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
)

type AccessClaims struct {
	SubjectID         domain.AccountID
	CredentialVersion int64
	IssuedAt          time.Time
	ExpiresAt         time.Time
}

type TokenIssuer interface {
	IssueAccess(ctx context.Context, accountID domain.AccountID, credentialVersion int64) (string, error)
	IssueRefresh(ctx context.Context, accountID domain.AccountID) (string, error)
}

type TokenVerifier interface {
	VerifyAccess(ctx context.Context, token string) (AccessClaims, error)
}
