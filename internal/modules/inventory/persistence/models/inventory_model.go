package inventory

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

/* */
type InventoryLocationModel struct {
	PrimaryKey
	MerchantID uuid.UUID      `gorm:"column:merchant_id;type:uuid;not null;uniqueIndex:ux_location_merchant_code,priority:1"`
	Code       string         `gorm:"column:code;type:text;not null;uniqueIndex:ux_location_merchant_code,priority:2"`
	Name       string         `gorm:"column:name;type:text;not null"`
	Address    datatypes.JSON `gorm:"column:address;type:jsonb;not null;default:'{}'"`
	IsActive   bool           `gorm:"column:is_active;type:boolean;not null;default:true"`
	CreatedAt  time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (InventoryLocationModel) TableName() string { return "inventory_locations" }

/* */
type InventoryBalanceModel struct {
	PrimaryKey
	MerchantID uuid.UUID `gorm:"column:merchant_id;type:uuid;not null"`
	SKUID      uuid.UUID `gorm:"column:sku_id;type:uuid;not null;uniqueIndex:ux_inventory_sku_location,priority:1"`
	LocationID uuid.UUID `gorm:"column:location_id;type:uuid;not null;uniqueIndex:ux_inventory_sku_location,priority:2"`
	OnHand     int64     `gorm:"column:on_hand;not null;default:0"`
	Reserved   int64     `gorm:"column:reserved;not null;default:0"`
	Version    int64     `gorm:"column:version;not null;default:1"`
	UpdatedAt  time.Time `gorm:"column:updated_at;not null;default:now()"`
}

func (InventoryBalanceModel) TableName() string { return "inventory_balances" }

/* */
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

type InventoryMovementModel struct {
	PrimaryKey
	MerchantID    uuid.UUID    `gorm:"column:merchant_id;type:uuid;not null;index"`
	SKUID         uuid.UUID    `gorm:"column:sku_id;type:uuid;not null;index"`
	LocationID    uuid.UUID    `gorm:"column:location_id;type:uuid;not null"`
	MovementType  MovementType `gorm:"column:movement_type;type:text;not null"`
	QuantityDelta int64        `gorm:"column:quantity_delta;not null"`
	ReferenceType *string      `gorm:"column:reference_type"`
	ReferenceID   *uuid.UUID   `gorm:"column:reference_id;type:uuid"`
	Reason        *string      `gorm:"column:reason"`
	ActorUserID   *uuid.UUID   `gorm:"column:actor_user_id;type:uuid"`
	CreatedAt     time.Time    `gorm:"column:created_at;not null;default:now()"`
}

func (InventoryMovementModel) TableName() string { return "inventory_movements" }

/* */
type ReservationStatus string

const (
	ReservationStatusActive    ReservationStatus = "active"
	ReservationStatusExpired   ReservationStatus = "expired"
	ReservationStatusReleased  ReservationStatus = "released"
	ReservationStatusCommitted ReservationStatus = "committed"
)

type InventoryReservationModel struct {
	PrimaryKey
	MerchantID uuid.UUID         `gorm:"column:merchant_id;type:uuid;not null;index"`
	OrderID    *uuid.UUID        `gorm:"column:order_id;type:uuid"`
	Status     ReservationStatus `gorm:"column:status;type:varchar(24);not null;default:active"`
	ExpiresAt  time.Time         `gorm:"column:expires_at;not null;index"`
	Timestamp  `gorm:"embedded"`
}

func (InventoryReservationModel) TableName() string { return "inventory_reservations" }

/* */
type InventoryReservationItemModel struct {
	PrimaryKey
	ReservationID uuid.UUID `gorm:"column:reservation_id;type:uuid;not null;index"`
	MerchantID    uuid.UUID `gorm:"column:merchant_id;type:uuid;not null"`
	SKUID         uuid.UUID `gorm:"column:sku_id;type:uuid;not null"`
	LocationID    uuid.UUID `gorm:"column:location_id;type:uuid;not null"`
	Quantity      int64     `gorm:"column:quantity;not null"`
	CreatedAt     time.Time `gorm:"column:created_at;not null;default:now()"`
}

func (InventoryReservationItemModel) TableName() string { return "inventory_reservation_items" }
