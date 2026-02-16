package entity

type Cart struct {
	BaseModel
	UserID           string  `gorm:"type:uuid;not null;index" json:"user_id"`
	ProductID        string  `gorm:"type:uuid;not null;index" json:"product_id"`
	ProductVariantID *string `gorm:"type:uuid;index" json:"product_variant_id,omitempty"`
	Quantity         int     `gorm:"default:1;not null" json:"quantity"`

	User           *User           `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Product        *Product        `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID;references:ID" json:"product_variant,omitempty"`
}

func (Cart) TableName() string {
	return "carts"
}
