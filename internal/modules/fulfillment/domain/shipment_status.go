package fulfillment

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type ShipmentStatus string

const (
	ShipmentStatusReady     ShipmentStatus = "ready"
	ShipmentStatusPending   ShipmentStatus = "pending"
	ShipmentStatusShipped   ShipmentStatus = "shipped"
	ShipmentStatusInTransit ShipmentStatus = "in_transit"
	ShipmentStatusDelivered ShipmentStatus = "delivered"
	ShipmentStatusException ShipmentStatus = "exception"
	ShipmentStatusCancelled ShipmentStatus = "cancelled"
)

func (o ShipmentStatus) IsValid() bool {
	switch o {
	case ShipmentStatusReady, ShipmentStatusCancelled,
		ShipmentStatusDelivered, ShipmentStatusException,
		ShipmentStatusInTransit, ShipmentStatusPending,
		ShipmentStatusShipped:
		return true
	default:
		return false
	}
}

func ParseShipmentStatus(raw string) (ShipmentStatus, error) {
	status := ShipmentStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid shipment status: %q", raw)
	}
	return status, nil
}

func (o ShipmentStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid shipment status %q", o)
	}
	return string(o), nil
}

func (o *ShipmentStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("shipment status: expecting a string, got %q", value)
	}
	status, err := ParseShipmentStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o ShipmentStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid shipment status %q", o)
	}
	return json.Marshal(o)
}

func (o *ShipmentStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseShipmentStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
