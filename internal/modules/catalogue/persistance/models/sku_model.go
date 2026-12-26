package catalogue

import (
	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

type SkuStatus string

const (
	SkuStatusActive       SkuStatus = "active"
	SkuStatusInactive     SkuStatus = "inactive"
	SkuStatusDiscontinued SkuStatus = "discontinued"
)

type SkusModel struct {
	PrimaryKey
	MerchantID uuid.UUID      `gorm:"column:merchant_id;type:uuid;not null;uniqueIndex:ux_sku_merchant_code,priority:1"`
	OfferID    uuid.UUID      `gorm:"column:offer_id;type:uuid;not null;index"`
	SkuCode    string         `gorm:"column:sku_code;type:text;not null;uniqueIndex:ux_sku_merchant_code,priority:2"`
	Title      string         `gorm:"column:title;type:text;not null"`
	PriceMinor int64          `gorm:"column:price_minor;type:bigint;not null"`
	Currency   string         `gorm:"column:currency;type:char(3);not null"`
	Attributes datatypes.JSON `gorm:"column:attributes;type:jsonb;not null;default:'{}'"`
	Status     SkuStatus      `gorm:"column:status;type:text;not null;default:active"`
	Timestamp  `gorm:"embedded"`
}

func (SkusModel) TableName() string { return "skus" }
