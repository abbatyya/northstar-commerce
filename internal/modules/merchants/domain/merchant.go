package merchant

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)


type Merchant struct {
	PrimaryKey
	LegalName       string
	DisplayName     string
	Slug            string
	Status          MerchantStatus
	DefaultCurrency string
	Timezone        string
	AuditTimestamp
}

/* */


type MerchantMemberships struct {
	PrimaryKey
	MerchantID uuid.UUID
	UserID     uuid.UUID
	Status     MembershipStatus
	InvitedBy  *uuid.UUID
	JoinedAt   *time.Time
	Timestamp
}

/* */
type MerchantRoles struct {
	PrimaryKey
	MerchantID  uuid.UUID
	Code        string
	Name        string
	Description *string
	CreatedAt   time.Time
}

/* */
type MerchantMembershipRole struct {
	PrimaryKey
	MembershipID uuid.UUID
	RoleID       uuid.UUID
	MerchantID   uuid.UUID
	CreatedAt    time.Time
}
