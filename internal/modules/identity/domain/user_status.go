package identity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusClosed    UserStatus = "closed"
	UserStatusSuspended UserStatus = "suspended"
)

func (o UserStatus) IsValid() bool {
	switch o {
	case UserStatusActive, UserStatusClosed, UserStatusSuspended:
		return true
	default:
		return false
	}
}

func ParseUserStatus(raw string) (UserStatus, error) {
	status := UserStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid user status: %q", raw)
	}
	return status, nil
}

func (o UserStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid user status %q", o)
	}
	return string(o), nil
}

func (o *UserStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("user status: expecting a string, got %q", value)
	}
	status, err := ParseUserStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o UserStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid user status %q", o)
	}
	return json.Marshal(o)
}

func (o *UserStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseUserStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
