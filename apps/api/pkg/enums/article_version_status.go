package enums

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type ArticleVersionStatus string

const (
	ArticleVersionStatusDraft     ArticleVersionStatus = "draft"
	ArticleVersionStatusPublished ArticleVersionStatus = "published"
	ArticleVersionStatusArchived  ArticleVersionStatus = "archived"
)

func (status ArticleVersionStatus) String() string { return string(status) }

func (status ArticleVersionStatus) Valid() bool {
	switch status {
	case ArticleVersionStatusDraft, ArticleVersionStatusPublished, ArticleVersionStatusArchived:
		return true
	default:
		return false
	}
}

func ParseArticleVersionStatus(raw string) (ArticleVersionStatus, error) {
	status := ArticleVersionStatus(strings.TrimSpace(raw))
	if !status.Valid() {
		return "", fmt.Errorf("invalid article version status %q", raw)
	}
	return status, nil
}

func (status ArticleVersionStatus) Value() (driver.Value, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("invalid article version status %q", status)
	}
	return status.String(), nil
}

func (status *ArticleVersionStatus) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan nil into article version status")
	}

	var raw string
	switch typed := value.(type) {
	case string:
		raw = typed
	case []byte:
		raw = string(typed)
	default:
		return fmt.Errorf("cannot scan %T into article version status", value)
	}

	parsed, err := ParseArticleVersionStatus(raw)
	if err != nil {
		return err
	}
	*status = parsed
	return nil
}
