package catalogue

import (
	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

type Skus struct {
	PrimaryKey
	MerchantID uuid.UUID
	OfferID    uuid.UUID
	SkuCode    string
	Title      string
	PriceMinor int64
	Currency   string
	Attributes datatypes.JSON
	Status     SkuStatus
	Timestamp
}
