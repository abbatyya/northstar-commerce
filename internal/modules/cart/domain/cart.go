package cart

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

/* */


type Cart struct {
	PrimaryKey
	UserID     *uuid.UUID
	MerchantID uuid.UUID
	Status     CartStatus
	Currency   *string
	ExpiresAt  *time.Time
	Timestamp
}

/* */
type CartItem struct {
	PrimaryKey
	MerchantID uuid.UUID
	CartID     uuid.UUID
	SKUID      uuid.UUID
	Quantity   int
	Timestamp
}
