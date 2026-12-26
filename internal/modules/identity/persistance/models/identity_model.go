package identity

import (
	"strings"
	"time"

	"gorm.io/gorm"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusClosed    UserStatus = "closed"
	UserStatusSuspended UserStatus = "suspended"
)

/* */
type UserModel struct {
	PrimaryKey
	Email           string     `gorm:"column:email;type:text;not null"`
	EmailNormalized string     `gorm:"column:email_normalized;type:text;not null;uniqueIndex:users_email_normalized_active,where:deleted_at IS NULL"`
	DisplayName     string     `gorm:"column:display_name;type:text;not null"`
	PhoneE164       *string    `gorm:"column:phone_e164;type:text"`
	AvatarURL       *string    `gorm:"column:avatar_url;type:text"`
	Status          UserStatus `gorm:"column:status;type:text;not null;default:active"`
	EmailVerifiedAt *time.Time `gorm:"column:email_verified_at;type:timestamptz"`
	AuditTimestamp  `gorm:"embedded"`
}

func (UserModel) TableName() string { return "users" }

// SetEmail keeps Email and EmailNormalized in step. Use it for every change.
func (u *UserModel) SetEmail(email string) {
	u.Email = strings.TrimSpace(email)
	u.EmailNormalized = strings.ToLower(u.Email)
}

func (u *UserModel) BeforeCreate(*gorm.DB) error {
	u.SetEmail(u.Email)
	return nil
}

/* */
type UserCredentialsModel struct {
	UserID            uuid.UUID  `gorm:"column:user_id;type:uuid;primaryKey"`
	PasswordHash      string     `gorm:"column:password_hash;type:text;not null;"`
	PasswordChangedAt time.Time  `gorm:"column:password_changed_at;type:timestamptz;not null;default:now()"`
	FailedAttempts    int        `gorm:"column:failed_attempts;not null;default:0;"`
	LockedUntil       *time.Time `gorm:"column:locked_until;"`
	Timestamp         `gorm:"embedded"`
}

func (UserCredentialsModel) TableName() string { return "user_credentials" }

/* */
type UserSessionsModel struct {
	PrimaryKey
	UserID     uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index:idx_user_sessions_user_expires,priority:1"`
	TokenHash  []byte     `gorm:"column:token_hash;type:bytea;not null;uniqueIndex"`
	LastSeenAt time.Time  `gorm:"column:last_seen_at;type:timestamptz;not null;default:now()"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;type:timestamptz;not null;index:idx_user_sessions_user_expires,priority:2"`
	RevokedAt  *time.Time `gorm:"column:revoked_at;type:timestamptz"`
	UserAgent  *string    `gorm:"column:user_agent;type:text"`
	IPAddress  *string    `gorm:"column:ip_address;type:inet"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (UserSessionsModel) TableName() string { return "user_sessions" }

/* */
type EmailVerificationTokenModel struct {
	PrimaryKey
	UserID     uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index"`
	TokenHash  []byte     `gorm:"column:token_hash;type:bytea;not null;uniqueIndex"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;type:timestamptz;not null"`
	ConsumedAt *time.Time `gorm:"column:consumed_at;type:timestamptz"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (EmailVerificationTokenModel) TableName() string { return "email_verification_tokens" }

/* */
type PasswordResetTokenModel struct {
	PrimaryKey
	UserID     uuid.UUID  `gorm:"column:user_id;type:uuid;not null;index"`
	TokenHash  []byte     `gorm:"column:token_hash;type:bytea;not null;uniqueIndex"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;type:timestamptz;not null"`
	ConsumedAt *time.Time `gorm:"column:consumed_at;type:timestamptz"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()"`
}

func (PasswordResetTokenModel) TableName() string { return "password_reset_tokens" }
