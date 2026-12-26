package identity

import (
	"time"

	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"
	"github.com/google/uuid"
)



/* */
type User struct {
	PrimaryKey
	Email           string
	EmailNormalized string
	DisplayName     string
	PhoneE164       *string
	AvatarURL       *string
	Status          UserStatus
	EmailVerifiedAt *time.Time
	AuditTimestamp
}

/* */
type UserCredentials struct {
	UserID            uuid.UUID
	PasswordHash      string
	PasswordChangedAt time.Time
	FailedAttempts    int
	LockedUntil       *time.Time
	Timestamp
}

/* */
type UserSessions struct {
	PrimaryKey
	UserID     uuid.UUID
	TokenHash  []byte
	LastSeenAt time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	UserAgent  *string
	IPAddress  *string
	CreatedAt  time.Time
}

/* */
type EmailVerificationToken struct {
	PrimaryKey
	UserID     uuid.UUID
	TokenHash  []byte
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}

/* */
type PasswordResetToken struct {
	PrimaryKey
	UserID     uuid.UUID
	TokenHash  []byte
	ExpiresAt  time.Time
	ConsumedAt *time.Time
	CreatedAt  time.Time
}
