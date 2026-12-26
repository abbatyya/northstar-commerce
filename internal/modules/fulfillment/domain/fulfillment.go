package fulfillment

import (
	"time"

	"github.com/google/uuid"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
)

/* */

type Shipment struct {
	PrimaryKey
	OrderID        uuid.UUID
	MerchantID     uuid.UUID
	Carrier        *string
	TrackingNumber *string
	Status         ShipmentStatus
	ShippedAt      *time.Time
	DeliveredAt    *time.Time
	Timestamp
}

/* */
type ShipmentItem struct {
	PrimaryKey
	OrderID     uuid.UUID
	ShipmentID  uuid.UUID
	OrderItemID uuid.UUID
	Quantity    int
	CreatedAt   time.Time
}
