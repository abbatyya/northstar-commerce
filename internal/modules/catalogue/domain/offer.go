package catalogue

import (
	"errors"
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

/* */

type Offer struct {
	PrimaryKey
	MerchantID  uuid.UUID
	ProductID   uuid.UUID
	Title       string
	Description *string
	Status      OfferStatus
	StartAt     *time.Time
	EndAt       *time.Time
	AuditTimestamp
}

func (o Offer) CanBePurchased(now time.Time) bool {
	if o.Status != OfferStatusActive {
		return false
	}

	if o.StartAt != nil && now.Before(*o.StartAt) {
		return false
	}

	if o.EndAt != nil && now.After(*o.EndAt) {
		return false
	}

	return true
}

func (o Offer) Activate() error {
	if o.Status != OfferStatusDraft &&
		o.Status != OfferStatusPaused {
		return errors.New("offer cannot be activated")
	}

	o.Status = OfferStatusActive
	return nil
}
