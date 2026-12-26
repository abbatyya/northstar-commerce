package payment

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type PaymentStatus string

const (
	PaymentStatusPending           PaymentStatus = "pending"
	PaymentStatusFailed            PaymentStatus = "failed"
	PaymentStatusCaptured          PaymentStatus = "captured"
	PaymentStatusRefunded          PaymentStatus = "refunded"
	PaymentStatusCancelled         PaymentStatus = "cancelled"
	PaymentStatusAuthorized        PaymentStatus = "authorized"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

func (o PaymentStatus) IsValid() bool {
	switch o {
	case PaymentStatusAuthorized, PaymentStatusCancelled,
		PaymentStatusCaptured, PaymentStatusFailed,
		PaymentStatusPartiallyRefunded, PaymentStatusPending,
		PaymentStatusRefunded:
		return true
	default:
		return false
	}
}

func ParsePaymentStatus(raw string) (PaymentStatus, error) {
	status := PaymentStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid payment status: %q", raw)
	}
	return status, nil
}

func (o PaymentStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid payment status %q", o)
	}
	return string(o), nil
}

func (o *PaymentStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("payment status: expecting a string, got %q", value)
	}
	status, err := ParsePaymentStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o PaymentStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid payment status %q", o)
	}
	return json.Marshal(o)
}

func (o *PaymentStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParsePaymentStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
