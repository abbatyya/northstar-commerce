package platformevent

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type IdempotencyState string

const (
	IdempotencyStateInProgress IdempotencyState = "in_progress"
	IdempotencyStateCompleted  IdempotencyState = "completed"
	IdempotencyStateFailed     IdempotencyState = "failed"
)

type IdempotencyKeyModel struct {
	PrimaryKey
	Scope          string           `gorm:"column:scope;not null;uniqueIndex:ux_idempotency_scope_key,priority:1"`
	IdempotencyKey string           `gorm:"column:idempotency_key;not null;uniqueIndex:ux_idempotency_scope_key,priority:2"`
	RequestHash    []byte           `gorm:"column:request_hash;type:bytea;not null"`
	State          IdempotencyState `gorm:"column:state;type:varchar(24);not null;default:in_progress"`
	ResponseStatus *int             `gorm:"column:response_status"`
	ResponseBody   datatypes.JSON   `gorm:"column:response_body;type:jsonb"`
	ResourceType   *string          `gorm:"column:resource_type"`
	ResourceID     *uuid.UUID       `gorm:"column:resource_id;type:uuid"`
	ExpiresAt      time.Time        `gorm:"column:expires_at;not null;index"`
	Timestamp      `gorm:"embedded"`
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

/* */
type OutboxEventModel struct {
	PrimaryKey
	AggregateType string         `gorm:"column:aggregate_type;not null"`
	AggregateID   uuid.UUID      `gorm:"column:aggregate_id;type:uuid;not null;index"`
	EventType     string         `gorm:"column:event_type;not null"`
	Payload       datatypes.JSON `gorm:"column:payload;type:jsonb;not null"`
	OccurredAt    time.Time      `gorm:"column:occurred_at;not null;default:now()"`
	AvailableAt   time.Time      `gorm:"column:available_at;not null;default:now()"`
	PublishedAt   *time.Time     `gorm:"column:published_at;index"`
	Attempts      int            `gorm:"column:attempts;not null;default:0"`
	LastError     *string        `gorm:"column:last_error"`
}

func (OutboxEventModel) TableName() string { return "outbox_events" }

/* */
type WebhookStatus string

const (
	WebhookStatusProcessing WebhookStatus = "processing"
	WebhookStatusProcessed  WebhookStatus = "processed"
	WebhookStatusReceived   WebhookStatus = "received"
	WebhookStatusFailed     WebhookStatus = "failed"
	WebhookStatusIgnored    WebhookStatus = "ignored"
)

type WebhookInboxModel struct {
	PrimaryKey
	Provider        string         `gorm:"column:provider;not null;uniqueIndex:ux_webhook_provider_event,priority:1"`
	ProviderEventID string         `gorm:"column:provider_event_id;not null;uniqueIndex:ux_webhook_provider_event,priority:2"`
	EventType       string         `gorm:"column:event_type;not null"`
	Payload         datatypes.JSON `gorm:"column:payload;type:jsonb;not null"`
	SignatureValid  bool           `gorm:"column:signature_verified;not null;default:false"`
	Status          WebhookStatus  `gorm:"column:status;type:text;not null;default:received"`
	ReceivedAt      time.Time      `gorm:"column:received_at;not null;default:now()"`
	ProcessedAt     *time.Time     `gorm:"column:processed_at"`
	LastError       *string        `gorm:"column:last_error"`
}

func (WebhookInboxModel) TableName() string { return "webhook_inbox" }

/* */
type AuditEventModel struct {
	PrimaryKey
	ActorUserID  *uuid.UUID     `gorm:"column:actor_user_id;type:uuid;index"`
	MerchantID   *uuid.UUID     `gorm:"column:merchant_id;type:uuid;index"`
	Action       string         `gorm:"column:action;not null"`
	ResourceType string         `gorm:"column:resource_type;not null"`
	ResourceID   *uuid.UUID     `gorm:"column:resource_id;type:uuid"`
	IPAddress    *string        `gorm:"column:ip_address;type:inet"`
	UserAgent    *string        `gorm:"column:user_agent"`
	Metadata     datatypes.JSON `gorm:"column:metadata;type:jsonb;not null;default:'{}'"`
	OccurredAt   time.Time      `gorm:"column:occurred_at;not null;default:now();index"`
}

func (AuditEventModel) TableName() string { return "audit_events" }
