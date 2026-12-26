package payment

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)

type Payment struct {
	PrimaryKey
	OrderID           uuid.UUID
	Provider          string
	ProviderReference *string
	Status            PaymentStatus
	AmountMinor       int64
	Currency          string
	Timestamp
}

/* */

type PaymentAttempt struct {
	PrimaryKey
	PaymentID         uuid.UUID
	AttemptNumber     int
	ProviderReference *string
	Status            PaymentAttemptStatus
	RequestID         *string
	FailureCode       *string
	FailureMessage    *string
	CreatedAt         time.Time
}

/* */

type Refund struct {
	PrimaryKey
	PaymentID         uuid.UUID
	ProviderReference *string
	Status            RefundStatus
	AmountMinor       int64
	Currency          string
	Reason            *string
	Timestamp
}
