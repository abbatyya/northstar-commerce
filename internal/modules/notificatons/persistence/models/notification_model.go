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

type NotificationModel struct {
	PrimaryKey
	UserID      uuid.UUID          `gorm:"column:user_id;type:uuid;not null;index:idx_notifications_user_created,priority:1"`
	MerchantID  *uuid.UUID         `gorm:"column:merchant_id;type:uuid"`
	Type        string             `gorm:"column:type;type:text;not null"`
	Title       string             `gorm:"column:title;type:text;not null"`
	Body        string             `gorm:"column:body;type:text;not null"`
	Payload     datatypes.JSON     `gorm:"column:payload;type:jsonb;not null;default:'{}'"`
	Status      NotificationStatus `gorm:"column:status;type:text;not null;default:pending"`
	ScheduledAt *time.Time         `gorm:"column:scheduled_at"`
	SentAt      *time.Time         `gorm:"column:sent_at"`
	ReadAt      *time.Time         `gorm:"column:read_at"`
	CreatedAt   time.Time          `gorm:"column:created_at;not null;default:now();index:idx_notifications_user_created,priority:2,sort:desc"`
	UpdatedAt   time.Time          `gorm:"column:updated_at;not null;default:now()"`
}

func (NotificationModel) TableName() string {
	return "notifications"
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

type NotificationDeliveryModel struct {
	ID                uuid.UUID           `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	NotificationID    uuid.UUID           `gorm:"column:notification_id;type:uuid;not null;uniqueIndex:ux_notification_channel,priority:1"`
	Channel           NotificationChannel `gorm:"column:channel;type:text;not null;uniqueIndex:ux_notification_channel,priority:2"`
	Recipient         string              `gorm:"column:recipient;type:text;not null"`
	Status            DeliveryStatus      `gorm:"column:status;type:text;not null;default:pending"`
	Provider          *string             `gorm:"column:provider"`
	ProviderReference *string             `gorm:"column:provider_reference"`
	Attempts          int                 `gorm:"column:attempts;not null;default:0"`
	LastError         *string             `gorm:"column:last_error"`
	SentAt            *time.Time          `gorm:"column:sent_at"`
	Timestamp         `gorm:"embedded"`
}

func (NotificationDeliveryModel) TableName() string {
	return "notification_deliveries"
}
