package bootstrap

import (
	"context"

	"uuid"

	authports "github.com/zchelalo/comledge/apps/api/internal/modules/auth/ports"
)

// tokenSubjectVerifier adapts the auth module token verifier to the narrow
// contract declared by the shared HTTP middleware. Only the subject crosses the
// boundary; the module keeps owning account state and credential versions.
type tokenSubjectVerifier struct {
	verifier authports.TokenVerifier
}

func (adapter tokenSubjectVerifier) VerifyAccess(ctx context.Context, token string) (uuid.UUID, error) {
	claims, err := adapter.verifier.VerifyAccess(ctx, token)
	if err != nil {
		return uuid.UUID{}, err
	}
	return claims.SubjectID.UUID(), nil
}
