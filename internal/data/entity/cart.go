package entity

type Cart struct {
	BaseModel
	UserID    string `gorm:"type:uuid;not null;index" json:"user_id"`
	ProductID string `gorm:"type:uuid;not null;index" json:"product_id"`
	Quantity  int    `gorm:"default:1;not null" json:"quantity"`

	User    *User    `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Product *Product `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (Cart) TableName() string {
	return "carts"
}
