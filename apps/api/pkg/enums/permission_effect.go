package enums

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type PermissionEffect string

const (
	PermissionEffectAllow PermissionEffect = "allow"
	PermissionEffectDeny  PermissionEffect = "deny"
)

func (effect PermissionEffect) String() string { return string(effect) }

func (effect PermissionEffect) Valid() bool {
	switch effect {
	case PermissionEffectAllow, PermissionEffectDeny:
		return true
	default:
		return false
	}
}

func ParsePermissionEffect(raw string) (PermissionEffect, error) {
	effect := PermissionEffect(strings.TrimSpace(raw))
	if !effect.Valid() {
		return "", fmt.Errorf("invalid permission effect %q", raw)
	}
	return effect, nil
}

func (effect PermissionEffect) Value() (driver.Value, error) {
	if !effect.Valid() {
		return nil, fmt.Errorf("invalid permission effect %q", effect)
	}
	return effect.String(), nil
}

func (effect *PermissionEffect) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan nil into permission effect")
	}

	var raw string
	switch typed := value.(type) {
	case string:
		raw = typed
	case []byte:
		raw = string(typed)
	default:
		return fmt.Errorf("cannot scan %T into permission effect", value)
	}

	parsed, err := ParsePermissionEffect(raw)
	if err != nil {
		return err
	}
	*effect = parsed
	return nil
}
