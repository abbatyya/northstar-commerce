package platformevent

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type IdempotencyState string

const (
	IdempotencyStateInProgress IdempotencyState = "in_progress"
	IdempotencyStateCompleted  IdempotencyState = "completed"
	IdempotencyStateFailed     IdempotencyState = "failed"
)

func (o IdempotencyState) IsValid() bool {
	switch o {
	case IdempotencyStateInProgress, IdempotencyStateCompleted, IdempotencyStateFailed:
		return true
	default:
		return false
	}
}

func ParseIdempotencyState(raw string) (IdempotencyState, error) {
	status := IdempotencyState(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid idempotency state: %q", raw)
	}
	return status, nil
}

func (o IdempotencyState) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid idempotency state %q", o)
	}
	return string(o), nil
}

func (o *IdempotencyState) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("idempotency state: expecting a string, got %q", value)
	}
	status, err := ParseIdempotencyState(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o IdempotencyState) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid idempotency state %q", o)
	}
	return json.Marshal(o)
}

func (o *IdempotencyState) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseIdempotencyState(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
