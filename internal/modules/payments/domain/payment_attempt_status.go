package payment

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type PaymentAttemptStatus string

const (
	PaymentAttemptStatusFailed    PaymentAttemptStatus = "failed"
	PaymentAttemptStatusPending   PaymentAttemptStatus = "pending"
	PaymentAttemptStatusSucceeded PaymentAttemptStatus = "succeeded"
	PaymentAttemptStatusInitiated PaymentAttemptStatus = "initiated"
	PaymentAttemptStatusCancelled PaymentAttemptStatus = "cancelled"
)

func (o PaymentAttemptStatus) IsValid() bool {
	switch o {
	case PaymentAttemptStatusCancelled, PaymentAttemptStatusFailed,
		PaymentAttemptStatusInitiated, PaymentAttemptStatusPending,
		PaymentAttemptStatusSucceeded:
		return true
	default:
		return false
	}
}

func ParsePaymentAttemptStatus(raw string) (PaymentAttemptStatus, error) {
	status := PaymentAttemptStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid payment attempt status: %q", raw)
	}
	return status, nil
}

func (o PaymentAttemptStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid payment attempt status %q", o)
	}
	return string(o), nil
}

func (o *PaymentAttemptStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("payment attempt status: expecting a string, got %q", value)
	}
	status, err := ParsePaymentAttemptStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o PaymentAttemptStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid payment attempt status %q", o)
	}
	return json.Marshal(o)
}

func (o *PaymentAttemptStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParsePaymentAttemptStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
