package fulfillment

import (
	"time"

	"github.com/google/uuid"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
)

/* */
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

type ShipmentModel struct {
	PrimaryKey
	OrderID        uuid.UUID      `gorm:"column:order_id;type:uuid;not null;index"`
	MerchantID     uuid.UUID      `gorm:"column:merchant_id;type:uuid;not null;index"`
	Carrier        *string        `gorm:"column:carrier"`
	TrackingNumber *string        `gorm:"column:tracking_number"`
	Status         ShipmentStatus `gorm:"column:status;type:varchar(24);not null;default:pending"`
	ShippedAt      *time.Time     `gorm:"column:shipped_at"`
	DeliveredAt    *time.Time     `gorm:"column:delivered_at"`
	Timestamp      `gorm:"embedded"`
}

func (ShipmentModel) TableName() string { return "shipments" }

/* */
type ShipmentItemModel struct {
	PrimaryKey
	OrderID     uuid.UUID `gorm:"column:order_id;type:uuid;not null"`
	ShipmentID  uuid.UUID `gorm:"column:shipment_id;type:uuid;not null;uniqueIndex:ux_shipment_order_item,priority:1"`
	OrderItemID uuid.UUID `gorm:"column:order_item_id;type:uuid;not null;uniqueIndex:ux_shipment_order_item,priority:2"`
	Quantity    int       `gorm:"column:quantity;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (ShipmentItemModel) TableName() string { return "shipment_items" }
