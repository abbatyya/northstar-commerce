package inventory

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

/* */
type InventoryLocation struct {
	PrimaryKey
	MerchantID uuid.UUID
	Code       string
	Name       string
	Address    datatypes.JSON
	IsActive   bool
	CreatedAt  time.Time
}

/* */
type InventoryBalance struct {
	PrimaryKey
	MerchantID uuid.UUID
	SKUID      uuid.UUID
	LocationID uuid.UUID
	OnHand     int64
	Reserved   int64
	Version    int64
	UpdatedAt  time.Time
}

/* */

type InventoryMovement struct {
	PrimaryKey
	MerchantID    uuid.UUID
	SKUID         uuid.UUID
	LocationID    uuid.UUID
	MovementType  MovementType
	QuantityDelta int64
	ReferenceType *string
	ReferenceID   *uuid.UUID
	Reason        *string
	ActorUserID   *uuid.UUID
	CreatedAt     time.Time
}

/* */

type InventoryReservation struct {
	PrimaryKey
	MerchantID uuid.UUID
	OrderID    *uuid.UUID
	Status     ReservationStatus
	ExpiresAt  time.Time
	Timestamp
}

/* */
type InventoryReservationItem struct {
	PrimaryKey
	ReservationID uuid.UUID
	MerchantID    uuid.UUID
	SKUID         uuid.UUID
	LocationID    uuid.UUID
	Quantity      int64
	CreatedAt     time.Time
}
