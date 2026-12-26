package catalogue

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

/* */
type OfferStatus string

const (
	OfferStatusDraft    OfferStatus = "draft"
	OfferStatusPaused   OfferStatus = "paused"
	OfferStatusActive   OfferStatus = "active"
	OfferStatusArchived OfferStatus = "archived"
)

type OfferModel struct {
	PrimaryKey
	MerchantID     uuid.UUID   `gorm:"column:merchant_id;type:uuid;not null;index"`
	ProductID      uuid.UUID   `gorm:"column:product_id;type:uuid;not null;index"`
	Title          string      `gorm:"column:title;type:text;not null"`
	Description    *string     `gorm:"column:description;type:text"`
	Status         OfferStatus `gorm:"column:status;type:varchar(24);not null;default:draft;index"`
	StartAt        *time.Time  `gorm:"column:start_at;type:timestamptz"`
	EndAt          *time.Time  `gorm:"column:end_at;type:timestamptz"`
	AuditTimestamp `gorm:"embedded"`
}

func (OfferModel) TableName() string { return "offers" }
