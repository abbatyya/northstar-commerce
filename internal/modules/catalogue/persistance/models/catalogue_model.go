package catalogue

import (
	. "github.com/abbatyya/northstar-commerce/internal/modules/_shared"

	"github.com/google/uuid"
)

type CategoryModel struct {
	PrimaryKey
	ParentID    *uuid.UUID `gorm:"column:parent_id;type:uuid;index"`
	Name        string     `gorm:"column:name;type:text;not null"`
	Slug        string     `gorm:"column:slug;type:text;not null;uniqueIndex"`
	Description *string    `gorm:"column:description;type:text;"`
	Position    int        `gorm:"column:position;type:integer;not null;default:0"`
	IsActive    bool       `gorm:"column:is_active;type:boolean;not null;default:true"`
	Timestamp   `gorm:"embedded"`
}

func (CategoryModel) TableName() string { return "categories" }
