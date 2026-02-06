package entity

import "time"

type InventoryLog struct {
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductVariantID string    `gorm:"type:uuid;not null;index" json:"product_variant_id"`
	UserID           string    `gorm:"type:uuid;index" json:"user_id,omitempty"`
	QuantityBefore   int       `gorm:"not null" json:"quantity_before"`
	QuantityAfter    int       `gorm:"not null" json:"quantity_after"`
	QuantityChange   int       `gorm:"not null" json:"quantity_change"`
	Type             string    `gorm:"type:varchar(50);not null" json:"type"`
	ReferenceID      string    `gorm:"type:varchar(100)" json:"reference_id,omitempty"`
	Description      string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`

	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID;references:ID" json:"product_variant,omitempty"`
	User           *User           `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

func (InventoryLog) TableName() string {
	return "inventory_logs"
}
