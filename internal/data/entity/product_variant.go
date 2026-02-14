package entity

type ProductVariant struct {
	BaseModel
	ProductID string `gorm:"type:uuid;not null;index" json:"product_id"`
	Title     string `gorm:"type:varchar(100);not null" json:"title"`
	Type      string `gorm:"type:varchar(50)" json:"type,omitempty"`
	IsActive  bool   `gorm:"default:true" json:"is_active"`

	Product       *Product       `gorm:"foreignKey:ProductID;references:ID" json:"product,omitempty"`
	InventoryLogs []InventoryLog `gorm:"foreignKey:ProductVariantID" json:"-"`
	OrderItems    []OrderItem    `gorm:"foreignKey:ProductVariantID" json:"-"`
}

func (ProductVariant) TableName() string {
	return "product_variants"
}
