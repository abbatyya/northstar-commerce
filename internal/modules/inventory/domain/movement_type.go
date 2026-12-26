package inventory

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type MovementType string

const (
	MovementTypeSale        MovementType = "sale"
	MovementTypeReturn      MovementType = "return"
	MovementTypeReceipt     MovementType = "receipt"
	MovementTypeRelease     MovementType = "release"
	MovementTypeAdjustment  MovementType = "adjustment"
	MovementTypeReservation MovementType = "reservation"
	MovementTypeTransferIn  MovementType = "transfer_in"
	MovementTypeTransferOut MovementType = "transfer_out"
)

func (o MovementType) IsValid() bool {
	switch o {
	case MovementTypeSale, MovementTypeReceipt,
		MovementTypeReturn, MovementTypeRelease,
		MovementTypeAdjustment, MovementTypeReservation,
		MovementTypeTransferIn, MovementTypeTransferOut:
		return true
	default:
		return false
	}
}

func ParseMovementType(raw string) (MovementType, error) {
	status := MovementType(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid movement type: %q", raw)
	}
	return status, nil
}

func (o MovementType) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid movement type %q", o)
	}
	return string(o), nil
}

func (o *MovementType) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("MovementType: expecting a string, got %q", value)
	}
	status, err := ParseMovementType(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o MovementType) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid movement type %q", o)
	}
	return json.Marshal(o)
}

func (o *MovementType) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseMovementType(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
