package create

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"uuid"

	"github.com/zchelalo/comledge/apps/api/internal/modules/article/application/slugcommon"
	"github.com/zchelalo/comledge/apps/api/internal/modules/article/domain"
)

func creationBodyHash(cmd Command) string {
	hash := sha256.New()
	write := func(value string) {
		_, _ = io.WriteString(hash, value)
		_, _ = hash.Write([]byte{0})
	}
	// The version tag keeps hashes comparable only within the same rule set.
	write("v1")
	write(cmd.Slug)
	write(cmd.ArticleTypeID.String())
	write(cmd.ArticleLevelID.String())
	if cmd.SectionID != nil {
		write(cmd.SectionID.String())
	} else {
		write("")
	}
	write(cmd.Title)
	_, _ = hash.Write(canonicalJSON(cmd.ContentJSON))
	_, _ = hash.Write([]byte{0})
	write(cmd.ContentText)
	return hex.EncodeToString(hash.Sum(nil))
}

// canonicalJSON re-encodes a JSON document so that equivalent serializations
// (key order, whitespace, number formatting) hash identically. Object keys are
// sorted by encoding/json and UseNumber avoids float precision loss.
func canonicalJSON(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return []byte{}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return raw
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return raw
	}
	return encoded
}

func newArticleSlug(value string) (domain.Slug, error) {
	return slugcommon.Parse(value)
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
