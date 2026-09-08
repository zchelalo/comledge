package pagination

import (
	"encoding/base64"
	"fmt"

	"uuid"
)

func EncodeCursor(id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func DecodeCursor(cursor string) (uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return uuid.Nil(), err
	}
	if len(raw) != 16 {
		return uuid.Nil(), fmt.Errorf("invalid cursor format")
	}
	var id uuid.UUID
	copy(id[:], raw)
	return id, nil
}
