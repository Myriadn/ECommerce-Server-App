package entity

type ProductVariant struct {
	BaseModel
	ProductID       string  `gorm:"type:uuid;not null;index" json:"product_id"`
	Name            string  `gorm:"type:varchar(100);not null" json:"name"`
	SKU             string  `gorm:"type:varchar(100);unique;not null" json:"sku"`
	Stock           int     `gorm:"type:int;default:0" json:"stock"`
	PriceAdjustment float64 `gorm:"type:decimal(15,2);default:0" json:"price_adjustment"`
	Color           string  `gorm:"type:varchar(50)" json:"color,omitempty"`
	Size            string  `gorm:"type:varchar(50)" json:"size,omitempty"`
	Title           string  `gorm:"type:varchar(100);not null" json:"title"`
	Type            string  `gorm:"type:varchar(50)" json:"type,omitempty"`
	IsActive        bool    `gorm:"default:true" json:"is_active"`

	Product       *Product       `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	InventoryLogs []InventoryLog `gorm:"foreignKey:ProductVariantID" json:"-"`
	OrderItems    []OrderItem    `gorm:"foreignKey:ProductVariantID" json:"-"`
}

func (ProductVariant) TableName() string {
	return "product_variants"
}
