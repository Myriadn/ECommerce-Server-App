package entity

import "time"

type OrderItem struct {
	ID                  string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID             string    `gorm:"type:uuid;not null;index" json:"order_id"`
	ProductID           string    `gorm:"type:uuid;not null;index" json:"product_id"`
	ProductVariantID    *string   `gorm:"type:uuid;index" json:"product_variant_id,omitempty"`
	ProductNameSnapshot string    `gorm:"type:varchar(200);not null" json:"product_name_snapshot"`
	VariantNameSnapshot string    `gorm:"type:varchar(100)" json:"variant_name_snapshot,omitempty"`
	SKUSnapshot         string    `gorm:"type:varchar(100)" json:"sku_snapshot"`
	ImageURLSnapshot    string    `gorm:"type:varchar(255)" json:"image_url_snapshot,omitempty"`
	Quantity            int       `gorm:"not null" json:"quantity"`
	UnitPrice           float64   `gorm:"type:decimal(15,2);not null" json:"unit_price"`
	Subtotal            float64   `gorm:"type:decimal(15,2);not null" json:"subtotal"`
	DiscountAmount      float64   `gorm:"type:decimal(15,2);default:0" json:"discount_amount"`
	CreatedAt           time.Time `gorm:"autoCreateTime" json:"created_at"`

	Order          *Order          `gorm:"foreignKey:OrderID;references:ID" json:"order,omitempty"`
	Product        *Product        `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	ProductVariant *ProductVariant `gorm:"foreignKey:ProductVariantID;references:ID" json:"product_variant,omitempty"`
	Reviews        []ProductReview `gorm:"foreignKey:OrderItemID" json:"-"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
