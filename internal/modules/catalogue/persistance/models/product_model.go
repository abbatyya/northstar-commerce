package catalogue

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

/* */
type ProductStatus string

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusArchived  ProductStatus = "archived"
	ProductStatusPublished ProductStatus = "published"
)

type ProductModel struct {
	PrimaryKey
	CategoryID     *uuid.UUID     `gorm:"column:category_id;type:uuid;index"`
	Title          string         `gorm:"column:title;type:text;not null"`
	Slug           string         `gorm:"column:slug;type:text;not null;uniqueIndex:products_slug_active,where:deleted_at IS NULL"`
	Description    *string        `gorm:"column:description;type:text"`
	Brand          *string        `gorm:"column:brand;type:text"`
	Status         ProductStatus  `gorm:"column:status;type:varchar(20);not null;default:draft"`
	Attributes     datatypes.JSON `gorm:"column:attributes;type:jsonb;not null;default:'{}'"`
	AuditTimestamp `gorm:"embedded"`
}

func (ProductModel) TableName() string { return "products" }

/* */

type ProductMediaModel struct {
	PrimaryKey
	ProductID uuid.UUID `gorm:"column:product_id;type:uuid;not null;uniqueIndex:ux_product_media_key,priority:1"`
	ObjectKey string    `gorm:"column:object_key;type:text;not null;uniqueIndex:ux_product_media_key,priority:2"`
	MediaType string    `gorm:"column:media_type;type:text;not null"`
	AltText   *string   `gorm:"column:alt_text;type:text"`
	Position  int       `gorm:"column:position;type:int;not null;default:0"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (ProductMediaModel) TableName() string { return "product_media" }
