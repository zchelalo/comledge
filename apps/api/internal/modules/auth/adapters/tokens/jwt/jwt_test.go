package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/auth/domain"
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

	token, err := issuer.IssueAccess(context.Background(), accountID, 0)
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
	if claims.CredentialVersion != 0 {
		t.Fatalf("credential version = %d, want 0", claims.CredentialVersion)
	}
}

func TestIssueAndVerifyAccessTokenCarriesCredentialVersion(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := &Keys{AccessPrivate: key, AccessPublic: &key.PublicKey, RefreshPrivate: key}
	clock := fixedClock{now: time.Now().UTC().Truncate(time.Second)}
	accountID, _ := domain.NewAccountID(uuid.NewV7())
	issuer := NewIssuer(keys, clock, "comledge-test", time.Minute, time.Hour)

	token, err := issuer.IssueAccess(context.Background(), accountID, 4)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := NewVerifier(keys, "comledge-test").VerifyAccess(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.CredentialVersion != 4 {
		t.Fatalf("credential version = %d, want 4", claims.CredentialVersion)
	}
}
