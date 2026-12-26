package inventory

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type ReservationStatus string

const (
	ReservationStatusActive    ReservationStatus = "active"
	ReservationStatusExpired   ReservationStatus = "expired"
	ReservationStatusReleased  ReservationStatus = "released"
	ReservationStatusCommitted ReservationStatus = "committed"
)

func (o ReservationStatus) IsValid() bool {
	switch o {
	case ReservationStatusActive, ReservationStatusExpired,
		ReservationStatusReleased, ReservationStatusCommitted:
		return true
	default:
		return false
	}
}

func ParseReservationStatus(raw string) (ReservationStatus, error) {
	status := ReservationStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid reservation status: %q", raw)
	}
	return status, nil
}

func (o ReservationStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid reservation status %q", o)
	}
	return string(o), nil
}

func (o *ReservationStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("reservation status: expecting a string, got %q", value)
	}
	status, err := ParseReservationStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o ReservationStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid reservation status %q", o)
	}
	return json.Marshal(o)
}

func (o *ReservationStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseReservationStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
