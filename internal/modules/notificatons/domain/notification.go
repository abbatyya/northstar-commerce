package notification

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type NotificationStatus string

const (
	NotificationStatusRead       NotificationStatus = "read"
	NotificationStatusSent       NotificationStatus = "sent"
	NotificationStatusFailed     NotificationStatus = "failed"
	NotificationStatusPending    NotificationStatus = "pending"
	NotificationStatusCancelled  NotificationStatus = "cancelled"
	NotificationStatusProcessing NotificationStatus = "processing"
)

type Notification struct {
	PrimaryKey
	UserID      uuid.UUID
	MerchantID  *uuid.UUID
	Type        string
	Title       string
	Body        string
	Payload     datatypes.JSON
	Status      NotificationStatus
	ScheduledAt *time.Time
	SentAt      *time.Time
	ReadAt      *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

/* */
type NotificationChannel string
type DeliveryStatus string

const (
	NotificationChannelInApp NotificationStatus = "in_app"
	NotificationChannelEmail NotificationStatus = "email"
	NotificationChannelPush  NotificationStatus = "push"
	NotificationChannelSms   NotificationStatus = "sms"
)

const (
	DeliveryStatusProcessing DeliveryStatus = "processing"
	DeliveryStatusPending    DeliveryStatus = "pending"
	DeliveryStatusFailed     DeliveryStatus = "failed"
	DeliveryStatusSent       DeliveryStatus = "sent"
)

type NotificationDelivery struct {
	ID                uuid.UUID
	NotificationID    uuid.UUID
	Channel           NotificationChannel
	Recipient         string
	Status            DeliveryStatus
	Provider          *string
	ProviderReference *string
	Attempts          int
	LastError         *string
	SentAt            *time.Time
	Timestamp
}
