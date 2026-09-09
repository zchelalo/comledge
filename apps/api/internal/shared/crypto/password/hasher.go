package password

import "context"

type Hasher interface {
	Hash(ctx context.Context, plainText string) (string, error)
	Compare(ctx context.Context, hash string, plainText string) error
}
