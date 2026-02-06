package entity

import "time"

type Wishlist struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    string    `gorm:"type:uuid;not null;index" json:"user_id"`
	ProductID string    `gorm:"type:uuid;not null;index" json:"product_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	User    *User    `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Product *Product `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
}

func (Wishlist) TableName() string {
	return "wishlists"
}
