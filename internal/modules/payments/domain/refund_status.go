package payment

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type RefundStatus string

const (
	RefundStatusFailed    RefundStatus = "failed"
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusSucceeded RefundStatus = "succeeded"
	RefundStatusCancelled RefundStatus = "cancelled"
)

func (o RefundStatus) IsValid() bool {
	switch o {
	case RefundStatusCancelled, RefundStatusFailed,
		RefundStatusPending, RefundStatusSucceeded:
		return true
	default:
		return false
	}
}

func ParseRefundStatus(raw string) (RefundStatus, error) {
	status := RefundStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid refund status: %q", raw)
	}
	return status, nil
}

func (o RefundStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid refund status %q", o)
	}
	return string(o), nil
}

func (o *RefundStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("refund status: expecting a string, got %q", value)
	}
	status, err := ParseRefundStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o RefundStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid refund status %q", o)
	}
	return json.Marshal(o)
}

func (o *RefundStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseRefundStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
