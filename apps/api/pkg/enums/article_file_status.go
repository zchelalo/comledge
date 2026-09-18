package enums

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type ArticleFileStatus string

const (
	ArticleFileStatusUploading ArticleFileStatus = "uploading"
	ArticleFileStatusAvailable ArticleFileStatus = "available"
	ArticleFileStatusError     ArticleFileStatus = "error"
	ArticleFileStatusDeleted   ArticleFileStatus = "deleted"
)

func (status ArticleFileStatus) String() string { return string(status) }

func (status ArticleFileStatus) Valid() bool {
	switch status {
	case ArticleFileStatusUploading, ArticleFileStatusAvailable, ArticleFileStatusError, ArticleFileStatusDeleted:
		return true
	default:
		return false
	}
}

func ParseArticleFileStatus(raw string) (ArticleFileStatus, error) {
	status := ArticleFileStatus(strings.TrimSpace(raw))
	if !status.Valid() {
		return "", fmt.Errorf("invalid article file status %q", raw)
	}
	return status, nil
}

func (status ArticleFileStatus) Value() (driver.Value, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("invalid article file status %q", status)
	}
	return status.String(), nil
}

func (status *ArticleFileStatus) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan nil into article file status")
	}
	var raw string
	switch typed := value.(type) {
	case string:
		raw = typed
	case []byte:
		raw = string(typed)
	default:
		return fmt.Errorf("cannot scan %T into article file status", value)
	}
	parsed, err := ParseArticleFileStatus(raw)
	if err != nil {
		return err
	}
	*status = parsed
	return nil
}
