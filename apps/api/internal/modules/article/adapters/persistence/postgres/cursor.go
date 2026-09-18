package postgres

import (
	"encoding/base64"
	"encoding/json"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/pkg/apperror"
	"github.com/zchelalo/comledge/apps/api/pkg/pagination"
)

type articleCursor struct {
	Direction string    `json:"d"`
	ID        uuid.UUID `json:"i"`
}

func encodeArticleCursor(d string, id uuid.UUID) string {
	b, _ := json.Marshal(articleCursor{d, id})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeArticleCursor(s string) (articleCursor, error) {
	var c articleCursor
	b, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil {
		return c, apperror.ErrInvalidCursor.Because(e)
	}
	if e = json.Unmarshal(b, &c); e != nil || c.ID == uuid.Nil() ||
		(c.Direction != "next" && c.Direction != "previous") {
		return c, apperror.ErrInvalidCursor
	}
	return c, nil
}

func decodeID(s string) (*uuid.UUID, error) {
	if s == "" {
		return nil, nil
	}
	v, e := pagination.DecodeCursor(s)
	if e != nil {
		return nil, e
	}
	return &v, nil
}
