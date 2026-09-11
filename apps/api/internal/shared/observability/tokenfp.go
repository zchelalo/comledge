package observability

import (
	"crypto/sha256"
	"encoding/hex"
)

func TokenFingerprint(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])[:16]
}
