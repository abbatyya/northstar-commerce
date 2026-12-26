package catalogue

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"gorm.io/datatypes"

	"github.com/google/uuid"
)

/* */


type Product struct {
	PrimaryKey
	CategoryID  *uuid.UUID
	Title       string
	Slug        string
	Description *string
	Brand       *string
	Status      ProductStatus
	Attributes  datatypes.JSON
	AuditTimestamp
}

/* */
type ProductMedia struct {
	PrimaryKey
	ProductID uuid.UUID
	ObjectKey string
	MediaType string
	AltText   *string
	Position  int
	CreatedAt time.Time
}
