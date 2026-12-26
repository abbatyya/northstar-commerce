package catalogue

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type SkuStatus string

const (
	SkuStatusActive       SkuStatus = "active"
	SkuStatusInactive     SkuStatus = "inactive"
	SkuStatusDiscontinued SkuStatus = "discontinued"
)

func (o SkuStatus) IsValid() bool {
	switch o {
	case SkuStatusActive, SkuStatusInactive,
		SkuStatusDiscontinued:
		return true
	default:
		return false
	}
}

func ParseSkuStatus(raw string) (SkuStatus, error) {
	status := SkuStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid sku status: %q", raw)
	}
	return status, nil
}

func (o SkuStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid sku status %q", o)
	}
	return string(o), nil
}

func (o *SkuStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("sku status: expecting a string, got %q", value)
	}
	status, err := ParseSkuStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o SkuStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid sku status %q", o)
	}
	return json.Marshal(o)
}

func (o *SkuStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseSkuStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
