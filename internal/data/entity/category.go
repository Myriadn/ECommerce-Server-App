package entity

import "time"

type Category struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Slug        string    `gorm:"type:varchar(150);uniqueIndex;not null" json:"slug"`
	IconURL     string    `gorm:"type:varchar(255)" json:"icon_url,omitempty"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	Sequence    int       `gorm:"default:0" json:"sequence"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	Products []Product `gorm:"foreignKey:CategoryID" json:"-"`
}

func (Category) TableName() string {
	return "categories"
}
