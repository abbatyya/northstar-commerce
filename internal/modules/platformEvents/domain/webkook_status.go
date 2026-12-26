package platformevent

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type WebhookStatus string

const (
	WebhookStatusProcessing WebhookStatus = "processing"
	WebhookStatusProcessed  WebhookStatus = "processed"
	WebhookStatusReceived   WebhookStatus = "received"
	WebhookStatusFailed     WebhookStatus = "failed"
	WebhookStatusIgnored    WebhookStatus = "ignored"
)

func (o WebhookStatus) IsValid() bool {
	switch o {
	case WebhookStatusProcessed, WebhookStatusFailed,
		WebhookStatusIgnored, WebhookStatusProcessing, WebhookStatusReceived:
		return true
	default:
		return false
	}
}

func ParseWebhookStatus(raw string) (WebhookStatus, error) {
	status := WebhookStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid webhook status: %q", raw)
	}
	return status, nil
}

func (o WebhookStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid webhook status %q", o)
	}
	return string(o), nil
}

func (o *WebhookStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("webhook status: expecting a string, got %q", value)
	}
	status, err := ParseWebhookStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o WebhookStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid webhook status %q", o)
	}
	return json.Marshal(o)
}

func (o *WebhookStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseWebhookStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
