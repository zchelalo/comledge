package pagination

import (
	"encoding/base64"
	"encoding/json"
	"time"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
)

const (
	DirectionNext     = "next"
	DirectionPrevious = "previous"
)

type directedCursor struct {
	Direction string     `json:"d"`
	ID        uuid.UUID  `json:"i"`
	UpdatedAt *time.Time `json:"t,omitempty"`
}

func EncodeCursor(id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:])
}

func DecodeCursor(cursor string) (uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return uuid.Nil(), apperror.ErrInvalidCursor.Because(err)
	}
	if len(raw) != 16 {
		return uuid.Nil(), apperror.ErrInvalidCursor
	}
	var id uuid.UUID
	copy(id[:], raw)
	return id, nil
}

func EncodeDirected(direction string, id uuid.UUID) string {
	return EncodeDirectedAt(direction, id, nil)

}

func EncodeDirectedAt(direction string, id uuid.UUID, updatedAt *time.Time) string {
	raw, _ := json.Marshal(directedCursor{Direction: direction, ID: id, UpdatedAt: updatedAt})
	return base64.RawURLEncoding.EncodeToString(raw)
}

func DecodeDirected(cursor string) (string, uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", uuid.Nil(), apperror.ErrInvalidCursor.Because(err)
	}

	var decoded directedCursor
	if err = json.Unmarshal(raw, &decoded); err != nil || decoded.ID == uuid.Nil() ||
		(decoded.Direction != DirectionNext && decoded.Direction != DirectionPrevious) {
		return "", uuid.Nil(), apperror.ErrInvalidCursor
	}

	return decoded.Direction, decoded.ID, nil
}
