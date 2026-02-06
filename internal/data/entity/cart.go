package entity

type Cart struct {
	BaseModel
	UserID           string `gorm:"type:uuid;not null;index" json:"user_id"`
	ProductVariantID string `gorm:"type:uuid;not null;index" json:"product_variant_id"`
	Quantity         int    `gorm:"default:1;not null" json:"quantity"`

	User           *User           `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID;references:ID" json:"product_variant,omitempty"`
}

func (Cart) TableName() string {
	return "carts"
}
