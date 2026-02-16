package entity

type ProductReview struct {
	BaseModel
	ProductID   string  `gorm:"type:uuid;not null;index" json:"product_id"`
	UserID      string  `gorm:"type:uuid;not null;index" json:"user_id"`
	OrderItemID *string `gorm:"type:uuid;index" json:"order_item_id"`
	Rating      int     `gorm:"type:int;not null;check:rating >= 1 AND rating <= 5" json:"rating"`
	Comment     string  `gorm:"type:text" json:"comment,omitempty"`
	IsVerified  bool    `gorm:"default:false" json:"is_verified"`

	Product   *Product   `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	User      *User      `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	OrderItem *OrderItem `gorm:"foreignKey:OrderItemID;references:ID" json:"order_item,omitempty"`
}

func (ProductReview) TableName() string {
	return "product_reviews"
}
