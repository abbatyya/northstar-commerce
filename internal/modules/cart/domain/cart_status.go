package cart

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type CartStatus string

const (
	CartStatusActive    CartStatus = "active"
	CartStatusConverted CartStatus = "converted"
	CartStatusAbandoned CartStatus = "abandoned"
)

func (o CartStatus) IsValid() bool {
	switch o {
	case CartStatusActive, CartStatusConverted,
		CartStatusAbandoned:
		return true
	default:
		return false
	}
}

func ParseCartStatus(raw string) (CartStatus, error) {
	status := CartStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid cart status: %q", raw)
	}
	return status, nil
}

func (o CartStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid cart status %q", o)
	}
	return string(o), nil
}

func (o *CartStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("cart status: expecting a string, got %q", value)
	}
	status, err := ParseCartStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o CartStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid cart status %q", o)
	}
	return json.Marshal(o)
}

func (o *CartStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseCartStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
