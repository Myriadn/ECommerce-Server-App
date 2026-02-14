package entity

import "time"

type ProductImage struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID string    `gorm:"type:uuid;not null;index" json:"product_id"`
	ImageURL  string    `gorm:"type:varchar(255);not null" json:"image_url"`
	AltText   string    `gorm:"type:varchar(200)" json:"alt_text,omitempty"`
	Sequence  int       `gorm:"uniqueIndex;default:nextval('product_image_sequence')" json:"sequence"`
	IsPrimary bool      `gorm:"default:false" json:"is_primary"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	Product *Product `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (ProductImage) TableName() string {
	return "product_images"
}
