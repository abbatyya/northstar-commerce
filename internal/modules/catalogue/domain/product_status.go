package catalogue

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type ProductStatus string

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusArchived  ProductStatus = "archived"
	ProductStatusPublished ProductStatus = "published"
)

func (o ProductStatus) IsValid() bool {
	switch o {
	case ProductStatusDraft, ProductStatusArchived,
		ProductStatusPublished:
		return true
	default:
		return false
	}
}

func ParseProductStatus(raw string) (ProductStatus, error) {
	status := ProductStatus(raw)
	if !status.IsValid() {
		return "", fmt.Errorf("invalid product status: %q", raw)
	}
	return status, nil
}

func (o ProductStatus) Value() (driver.Value, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot persist invalid product status %q", o)
	}
	return string(o), nil
}

func (o *ProductStatus) Scan(value any) error {
	raw, ok := value.(string)
	if !ok {
		return fmt.Errorf("product status: expecting a string, got %q", value)
	}
	status, err := ParseProductStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}

func (o ProductStatus) MarshalJSON() ([]byte, error) {
	if !o.IsValid() {
		return nil, fmt.Errorf("cannot encode invalid product status %q", o)
	}
	return json.Marshal(o)
}

func (o *ProductStatus) UnMarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	status, err := ParseProductStatus(raw)
	if err != nil {
		return err
	}
	*o = status
	return nil
}
