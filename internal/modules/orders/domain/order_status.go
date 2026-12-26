package order

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type OrderStatus string

const (
	OrderStatusClosed           OrderStatus = "closed"
	OrderStatusPending          OrderStatus = "pending"
	OrderStatusCancelled        OrderStatus = "cancelled"
	OrderStatusConfirmed        OrderStatus = "confirmed"
	OrderStatusProcessing       OrderStatus = "processing"
	OrderStatusFulfilled        OrderStatus = "fulfilled"
	OrderStatusPartialFulfilled OrderStatus = "partially_fulfilled"
)

func (o OrderStatus) IsValid() bool {
	switch o {
	case OrderStatusCancelled, OrderStatusClosed, 
		OrderStatusConfirmed, OrderStatusFulfilled, 
		OrderStatusPartialFulfilled, OrderStatusPending, 
		OrderStatusProcessing:
		return true
	default:
		return false
	}
}

func ParseOrderStatus(raw string) (OrderStatus, error) {
	status := OrderStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid order status: %q", raw)
	}
	return status, nil
}

func (o OrderStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid order status %q", o)
	}
	return string(o), nil
}

func (o *OrderStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("order status: expecting a string, got %q", value)
	}
	status, err := ParseOrderStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o OrderStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid order status %q", o)
	}
	return json.Marshal(o)
}

func (o *OrderStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseOrderStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
