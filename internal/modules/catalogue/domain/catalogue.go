package catalogue

import (
	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

type Category struct {
	PrimaryKey
	ParentID    *uuid.UUID
	Name        string
	Slug        string
	Description *string
	Position    int
	IsActive    bool
	Timestamp
}
