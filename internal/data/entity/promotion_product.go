package entity

import "time"

type PromotionProduct struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	PromotionID string    `gorm:"type:uuid;not null;index" json:"promotion_id"`
	ProductID   string    `gorm:"type:uuid;not null;index" json:"product_id"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	Promotion *Promotion `gorm:"foreignKey:PromotionID;references:ID" json:"promotion,omitempty"`
	Product   *Product   `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (PromotionProduct) TableName() string {
	return "promotion_products"
}
