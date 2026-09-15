package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
	"uuid"
)

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }

func TestIssueAndVerifyAccessToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := &Keys{AccessPrivate: key, AccessPublic: &key.PublicKey, RefreshPrivate: key}
	clock := fixedClock{now: time.Now().UTC().Truncate(time.Second)}
	accountID, _ := domain.NewAccountID(uuid.NewV7())
	issuer := NewIssuer(keys, clock, "comledge-test", time.Minute, time.Hour)

	token, err := issuer.IssueAccess(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := NewVerifier(keys, "comledge-test").VerifyAccess(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.SubjectID != accountID {
		t.Fatalf("subject = %s, want %s", claims.SubjectID.String(), accountID.String())
	}
}
