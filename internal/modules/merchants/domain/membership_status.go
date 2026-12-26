package merchant

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type MembershipStatus string

const (
	MembershipStatusActive    MembershipStatus = "active"
	MembershipStatusInvited   MembershipStatus = "invited"
	MembershipStatusRevoked   MembershipStatus = "revoked"
	MembershipStatusSuspended MembershipStatus = "suspended"
)

func (o MembershipStatus) IsValid() bool {
	switch o {
	case MembershipStatusActive, MembershipStatusInvited,
		MembershipStatusSuspended, MembershipStatusRevoked:
		return true
	default:
		return false
	}
}

func ParseMembershipStatus(raw string) (MembershipStatus, error) {
	status := MembershipStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid membership status: %q", raw)
	}
	return status, nil
}

func (o MembershipStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid membership status %q", o)
	}
	return string(o), nil
}

func (o *MembershipStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("membership status: expecting a string, got %q", value)
	}
	status, err := ParseMembershipStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o MembershipStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid membership status %q", o)
	}
	return json.Marshal(o)
}

func (o *MembershipStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseMembershipStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
