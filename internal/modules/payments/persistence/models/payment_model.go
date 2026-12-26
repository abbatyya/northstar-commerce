package payment

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending           PaymentStatus = "pending"
	PaymentStatusFailed            PaymentStatus = "failed"
	PaymentStatusCaptured          PaymentStatus = "captured"
	PaymentStatusRefunded          PaymentStatus = "refunded"
	PaymentStatusCancelled         PaymentStatus = "cancelled"
	PaymentStatusAuthorized        PaymentStatus = "authorized"
	PaymentStatusPartiallyRefunded PaymentStatus = "partially_refunded"
)

type PaymentModel struct {
	PrimaryKey
	OrderID           uuid.UUID     `gorm:"column:order_id;type:uuid;not null;index"`
	Provider          string        `gorm:"column:provider;not null;uniqueIndex:ux_payment_provider_ref,priority:1"`
	ProviderReference *string       `gorm:"column:provider_reference;uniqueIndex:ux_payment_provider_ref,priority:2"`
	Status            PaymentStatus `gorm:"column:status;type:text;not null;default:pending"`
	AmountMinor       int64         `gorm:"column:amount_minor;not null"`
	Currency          string        `gorm:"column:currency;type:char(3);not null"`
	Timestamp         `gorm:"embedded"`
}

func (PaymentModel) TableName() string { return "payments" }

/* */
type PaymentAttemptStatus string

const (
	PaymentAttemptStatusFailed    PaymentAttemptStatus = "failed"
	PaymentAttemptStatusPending   PaymentAttemptStatus = "pending"
	PaymentAttemptStatusSucceeded PaymentAttemptStatus = "succeeded"
	PaymentAttemptStatusInitiated PaymentAttemptStatus = "initiated"
	PaymentAttemptStatusCancelled PaymentAttemptStatus = "cancelled"
)

type PaymentAttemptModel struct {
	PrimaryKey
	PaymentID         uuid.UUID            `gorm:"column:payment_id;type:uuid;not null;uniqueIndex:ux_payment_attempt_number,priority:1"`
	AttemptNumber     int                  `gorm:"column:attempt_number;not null;uniqueIndex:ux_payment_attempt_number,priority:2"`
	ProviderReference *string              `gorm:"column:provider_reference"`
	Status            PaymentAttemptStatus `gorm:"column:status;type:text;not null"`
	RequestID         *string              `gorm:"column:request_id"`
	FailureCode       *string              `gorm:"column:failure_code"`
	FailureMessage    *string              `gorm:"column:failure_message"`
	CreatedAt         time.Time            `gorm:"column:created_at;not null;default:now()"`
}

func (PaymentAttemptModel) TableName() string { return "payment_attempts" }

/* */
type RefundStatus string

const (
	RefundStatusFailed    RefundStatus = "failed"
	RefundStatusPending   RefundStatus = "pending"
	RefundStatusSucceeded RefundStatus = "succeeded"
	RefundStatusCancelled RefundStatus = "cancelled"
)

type RefundModel struct {
	PrimaryKey
	PaymentID         uuid.UUID    `gorm:"column:payment_id;type:uuid;not null;index"`
	ProviderReference *string      `gorm:"column:provider_reference"`
	Status            RefundStatus `gorm:"column:status;type:varchar(24);not null;default:pending"`
	AmountMinor       int64        `gorm:"column:amount_minor;not null"`
	Currency          string       `gorm:"column:currency;type:char(3);not null"`
	Reason            *string      `gorm:"column:reason"`
	Timestamp         `gorm:"embedded"`
}

func (RefundModel) TableName() string { return "refunds" }
