package catalogue

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type OfferStatus string

const (
	OfferStatusDraft    OfferStatus = "draft"
	OfferStatusPaused   OfferStatus = "paused"
	OfferStatusActive   OfferStatus = "active"
	OfferStatusArchived OfferStatus = "archived"
)

func (o OfferStatus) IsValid() bool {
	switch o {
	case OfferStatusPaused, OfferStatusActive, OfferStatusDraft, OfferStatusArchived:
		return true
	default:
		return false
	}
}

func ParseOfferStatus(raw string) (OfferStatus, error) {
	status := OfferStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid offer status: %q", raw)
	}
	return status, nil
}

func (o OfferStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid offer status %q", o)
	}
	return string(o), nil
}

func (o *OfferStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("offer status: expecting a string, got %q", value)
	}
	status, err := ParseOfferStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o OfferStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid offer status %q", o)
	}
	return json.Marshal(o)
}

func (o *OfferStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseOfferStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func CanTransitionOffer(from, to OfferStatus) bool {
	switch from {
	case OfferStatusDraft:
		return to == OfferStatusActive || to == OfferStatusArchived
	case OfferStatusActive:
		return to == OfferStatusPaused || to == OfferStatusArchived
	case OfferStatusPaused:
		return to == OfferStatusActive || to == OfferStatusArchived
	case OfferStatusArchived:
		return false
	default:
		return false
	}
}
