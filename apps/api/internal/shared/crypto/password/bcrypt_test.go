package password

import (
	"context"
	"testing"
)

func TestBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher(4)
	hash, err := hasher.Hash(context.Background(), "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err = hasher.Compare(context.Background(), hash, "secret"); err != nil {
		t.Fatal(err)
	}
	if err = hasher.Compare(context.Background(), hash, "wrong"); err == nil {
		t.Fatal("expected password mismatch")
	}
}
