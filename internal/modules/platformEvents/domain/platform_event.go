package platformevent

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
	"gorm.io/datatypes"
)


type IdempotencyKey struct {
	PrimaryKey
	Scope          string
	IdempotencyKey string
	RequestHash    []byte
	State          IdempotencyState
	ResponseStatus *int
	ResponseBody   datatypes.JSON
	ResourceType   *string
	ResourceID     *uuid.UUID
	ExpiresAt      time.Time
	Timestamp
}

/* */
type OutboxEvent struct {
	PrimaryKey
	AggregateType string
	AggregateID   uuid.UUID
	EventType     string
	Payload       datatypes.JSON
	OccurredAt    time.Time
	AvailableAt   time.Time
	PublishedAt   *time.Time
	Attempts      int
	LastError     *string
}

/* */


type WebhookInbox struct {
	PrimaryKey
	Provider        string
	ProviderEventID string
	EventType       string
	Payload         datatypes.JSON
	SignatureValid  bool
	Status          WebhookStatus
	ReceivedAt      time.Time
	ProcessedAt     *time.Time
	LastError       *string
}

/* */
type AuditEvent struct {
	PrimaryKey
	ActorUserID  *uuid.UUID
	MerchantID   *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	IPAddress    *string
	UserAgent    *string
	Metadata     datatypes.JSON
	OccurredAt   time.Time
}
