package order

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type OrderAddressType string

const (
	OrderAddressTypeShipping OrderAddressType = "shipping"
	OrderAddressTypeBilling  OrderAddressType = "billing"
)

func (o OrderAddressType) IsValid() bool {
	switch o {
	case OrderAddressTypeShipping, OrderAddressTypeBilling:
		return true
	default:
		return false
	}
}

func ParseOrderAddressType(raw string) (OrderAddressType, error) {
	status := OrderAddressType(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid address type: %q", raw)
	}
	return status, nil
}

func (o OrderAddressType) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid address type %q", o)
	}
	return string(o), nil
}

func (o *OrderAddressType) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("address type: expecting a string, got %q", value)
	}
	status, err := ParseOrderAddressType(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o OrderAddressType) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid address type %q", o)
	}
	return json.Marshal(o)
}

func (o *OrderAddressType) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseOrderAddressType(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
