package cart

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

/* */
type CartStatus string

const (
	CartStatusActive    CartStatus = "active"
	CartStatusConverted CartStatus = "converted"
	CartStatusAbandoned CartStatus = "abandoned"
)

type CartModel struct {
	PrimaryKey
	UserID     *uuid.UUID `gorm:"column:user_id;type:uuid;index"`
	MerchantID uuid.UUID  `gorm:"column:merchant_id;type:uuid;not null;index"`
	Status     CartStatus `gorm:"column:status;type:text;not null;default:active"`
	Currency   *string    `gorm:"column:currency;type:char(3)"`
	ExpiresAt  *time.Time `gorm:"column:expires_at"`
	Timestamp  `gorm:"embedded"`
}

func (CartModel) TableName() string { return "carts" }

/* */
type CartItemModel struct {
	PrimaryKey
	MerchantID uuid.UUID `gorm:"column:merchant_id;type:uuid;not null"`
	CartID     uuid.UUID `gorm:"column:cart_id;type:uuid;not null;uniqueIndex:ux_cart_sku,priority:1"`
	SKUID      uuid.UUID `gorm:"column:sku_id;type:uuid;not null;uniqueIndex:ux_cart_sku,priority:2"`
	Quantity   int       `gorm:"column:quantity;not null"`
	Timestamp  `gorm:"embedded"`
}

func (CartItemModel) TableName() string { return "cart_items" }
