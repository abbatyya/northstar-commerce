package merchant

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type MerchantStatus string

const (
	MerchantStatusActive    MerchantStatus = "active"
	MerchantStatusClosed    MerchantStatus = "closed"
	MerchantStatusPending   MerchantStatus = "pending"
	MerchantStatusSuspended MerchantStatus = "suspended"
)

func (o MerchantStatus) IsValid() bool {
	switch o {
	case MerchantStatusActive, MerchantStatusClosed,
		MerchantStatusSuspended, MerchantStatusPending:
		return true
	default:
		return false
	}
}

func ParseMerchantStatus(raw string) (MerchantStatus, error) {
	status := MerchantStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid merchant status: %q", raw)
	}
	return status, nil
}

func (o MerchantStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid merchant status %q", o)
	}
	return string(o), nil
}

func (o *MerchantStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("merchant status: expecting a string, got %q", value)
	}
	status, err := ParseMerchantStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o MerchantStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid merchant status %q", o)
	}
	return json.Marshal(o)
}

func (o *MerchantStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseMerchantStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
