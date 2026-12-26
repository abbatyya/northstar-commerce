package merchant

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)

type MerchantStatus string

const (
	MerchantStatusActive    MerchantStatus = "active"
	MerchantStatusClosed    MerchantStatus = "closed"
	MerchantStatusPending   MerchantStatus = "pending"
	MerchantStatusSuspended MerchantStatus = "suspended"
)

type MerchantModel struct {
	PrimaryKey
	LegalName       string         `gorm:"column:legal_name;type:varchar(200);not null"`
	DisplayName     string         `gorm:"column:display_name;type:varchar(160);not null"`
	Slug            string         `gorm:"column:slug;type:varchar(100);not null;uniqueIndex:merchants_slug_active,where:deleted_at IS NULL"`
	Status          MerchantStatus `gorm:"column:status;type:varchar(24);not null;default:pending"`
	DefaultCurrency string         `gorm:"column:default_currency;type:char(3);not null"`
	Timezone        string         `gorm:"column:timezone;type:text;not null;default:UTC"`
	AuditTimestamp  `gorm:"embedded"`
}

func (MerchantModel) TableName() string { return "merchants" }

/* */
type MembershipStatus string

const (
	MembershipStatusActive    MembershipStatus = "active"
	MembershipStatusInvited   MembershipStatus = "invited"
	MembershipStatusRevoked   MembershipStatus = "revoked"
	MembershipStatusSuspended MembershipStatus = "suspended"
)

type MerchantMembershipsModel struct {
	PrimaryKey
	MerchantID uuid.UUID        `gorm:"column:merchant_id;type:uuid;not null;uniqueIndex:ux_membership_merchant_user,priority:1"`
	UserID     uuid.UUID        `gorm:"column:user_id;type:uuid;not null;uniqueIndex:ux_membership_merchant_user,priority:2"`
	Status     MembershipStatus `gorm:"column:status;type:varchar(24);not null;default:invited"`
	InvitedBy  *uuid.UUID       `gorm:"column:invited_by;type:uuid"`
	JoinedAt   *time.Time       `gorm:"column:joined_at"`
	Timestamp  `gorm:"embedded"`
}

func (MerchantMembershipsModel) TableName() string { return "merchant_memberships" }

/* */
type MerchantRolesModel struct {
	PrimaryKey
	MerchantID  uuid.UUID `gorm:"column:merchant_id;type:uuid;not null;uniqueIndex:ux_merchant_role_code,priority:1"`
	Code        string    `gorm:"column:code;type:text;not null;uniqueIndex:ux_merchant_role_code,priority:2"`
	Name        string    `gorm:"column:name;type:text;not null"`
	Description *string   `gorm:"column:description;type:text;"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (MerchantRolesModel) TableName() string { return "merchant_roles" }

/* */
type MerchantMembershipRoleModel struct {
	PrimaryKey
	MembershipID uuid.UUID `gorm:"column:membership_id;type:uuid;not null;uniqueIndex:ux_membership_role,priority:1"`
	RoleID       uuid.UUID `gorm:"column:role_id;type:uuid;not null;uniqueIndex:ux_membership_role,priority:2"`
	MerchantID   uuid.UUID `gorm:"column:merchant_id;type:uuid;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (MerchantMembershipRoleModel) TableName() string { return "merchant_membership_roles" }
