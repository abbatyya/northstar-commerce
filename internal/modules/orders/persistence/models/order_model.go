package order

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

/* */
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

type OrderModel struct {
	PrimaryKey
	OrderNumber   string      `gorm:"column:order_number;type:text;not null;uniqueIndex"`
	UserID        uuid.UUID   `gorm:"column:user_id;type:uuid;not null;index"`
	MerchantID    uuid.UUID   `gorm:"column:merchant_id;type:uuid;not null;index"`
	Status        OrderStatus `gorm:"column:status;type:text;not null;default:pending;index"`
	Currency      string      `gorm:"column:currency;type:char(3);not null"`
	SubtotalMinor int64       `gorm:"column:subtotal_minor;type:bigint;not null"`
	DiscountMinor int64       `gorm:"column:discount_minor;type:bigint;not null;default:0"`
	TaxMinor      int64       `gorm:"column:tax_minor;type:bigint;not null;default:0"`
	ShippingMinor int64       `gorm:"column:shipping_minor;type:bigint;not null;default:0"`
	TotalMinor    int64       `gorm:"column:total_minor;type:bigint;not null"`
	PlacedAt      *time.Time  `gorm:"column:placed_at;type:timestamptz"`
	CancelledAt   *time.Time  `gorm:"column:cancelled_at;type:timestamptz"`
	Timestamp     `gorm:"embedded"`
}

func (OrderModel) TableName() string { return "orders" }

/* */
type OrderItemModel struct {
	PrimaryKey
	MerchantID           uuid.UUID      `gorm:"column:merchant_id;type:uuid;not null"`
	OrderID              uuid.UUID      `gorm:"column:order_id;type:uuid;not null;index"`
	SkuID                *uuid.UUID     `gorm:"column:sku_id;type:uuid"`
	Currency             string         `gorm:"column:currency;type:char(3);not null"`
	ProductTitleSnapshot string         `gorm:"column:product_title_snapshot;type:text;not null"`
	SkuCodeSnapshot      string         `gorm:"column:sku_code_snapshot;type:text;not null"`
	Quantity             int64          `gorm:"column:quantity;type:integer;not null"`
	UnitPriceMinor       int64          `gorm:"column:unit_price_minor;type:bigint;not null"`
	LineTotalMinor       int64          `gorm:"column:line_total_minor;type:bigint;not null"`
	AttributesSnapshot   datatypes.JSON `gorm:"column:attributes_snapshot;type:jsonb;not null;default:'{}'"`
	CreatedAt            time.Time      `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (OrderItemModel) TableName() string { return "order_items" }

/* */

type CustomerAddressModel struct {
	PrimaryKey
	UserID        uuid.UUID `gorm:"column:user_id;type:uuid;not null;index"`
	Label         *string   `gorm:"column:label;type:text"`
	RecipientName string    `gorm:"column:recipient_name;type:text;not null"`
	PhoneE164     string    `gorm:"column:phone_e164;type:text;not null"`
	Line1         string    `gorm:"column:line1;type:text;not null"`
	Line2         *string   `gorm:"column:line2;type:text"`
	City          string    `gorm:"column:city;type:text;not null"`
	Region        *string   `gorm:"column:region;type:text"`
	PostalCode    *string   `gorm:"column:postal_code;type:text"`
	CountryCode   string    `gorm:"column:country_code;type:char(2);not null"`
	IsDefault     bool      `gorm:"column:is_default;type:boolean;not null;default:false"`
	Timestamp     `gorm:"embedded"`
}

func (CustomerAddressModel) TableName() string { return "customer_addresses" }

/* */
type OrderAddressType string

const (
	OrderAddressTypeShipping OrderAddressType = "shipping"
	OrderAddressTypeBilling  OrderAddressType = "billing"
)

type OrderAddressSnapshotModel struct {
	PrimaryKey
	OrderID       uuid.UUID        `gorm:"column:order_id;type:uuid;not null;uniqueIndex:ux_order_address_type,priority:1"`
	AddressType   OrderAddressType `gorm:"column:address_type;type:text;not null;uniqueIndex:ux_order_address_type,priority:2"`
	RecipientName string           `gorm:"column:recipient_name;type:text;not null"`
	PhoneE164     string           `gorm:"column:phone_e164;type:text;not null"`
	Line1         string           `gorm:"column:line1;type:text;not null"`
	Line2         *string          `gorm:"column:line2;type:text"`
	City          string           `gorm:"column:city;type:text;not null"`
	Region        *string          `gorm:"column:region;type:text"`
	PostalCode    *string          `gorm:"column:postal_code;type:text"`
	CountryCode   string           `gorm:"column:country_code;type:char(2);not null"`
	Timestamp     `gorm:"embedded"`
}

func (OrderAddressSnapshotModel) TableName() string { return "order_address_snapshots" }
