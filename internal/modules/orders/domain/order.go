package order

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

/* */


type Order struct {
	PrimaryKey
	OrderNumber   string
	UserID        uuid.UUID
	MerchantID    uuid.UUID
	Status        OrderStatus
	Currency      string
	SubtotalMinor int64
	DiscountMinor int64
	TaxMinor      int64
	ShippingMinor int64
	TotalMinor    int64
	PlacedAt      *time.Time
	CancelledAt   *time.Time
	Timestamp
}

/* */
type OrderItem struct {
	PrimaryKey
	MerchantID           uuid.UUID
	OrderID              uuid.UUID
	SkuID                *uuid.UUID
	Currency             string
	ProductTitleSnapshot string
	SkuCodeSnapshot      string
	Quantity             int64
	UnitPriceMinor       int64
	LineTotalMinor       int64
	AttributesSnapshot   datatypes.JSON
	CreatedAt            time.Time
}

/* */

type CustomerAddress struct {
	PrimaryKey
	UserID        uuid.UUID
	Label         *string
	RecipientName string
	PhoneE164     string
	Line1         string
	Line2         *string
	City          string
	Region        *string
	PostalCode    *string
	CountryCode   string
	IsDefault     bool
	Timestamp
}

/* */


type OrderAddressSnapshot struct {
	PrimaryKey
	OrderID       uuid.UUID
	AddressType   OrderAddressType
	RecipientName string
	PhoneE164     string
	Line1         string
	Line2         *string
	City          string
	Region        *string
	PostalCode    *string
	CountryCode   string
	Timestamp
}
