package entity

import (
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"gorm.io/gorm"
)

type Product struct {
	BaseModel
	CategoryID   string  `gorm:"type:uuid;not null;index" json:"category_id"`
	Name         string  `gorm:"type:varchar(200);not null" json:"name"`
	Slug         string  `gorm:"type:varchar(250);uniqueIndex;not null" json:"slug"`
	SKU          string  `gorm:"type:varchar(100);uniqueIndex;not null" json:"sku"`
	Description  string  `gorm:"type:text" json:"description"`
	BasePrice    float64 `gorm:"type:decimal(15,2);not null" json:"base_price"`
	InitialStock int     `gorm:"default:0;index" json:"initial_stock"`
	IsPublished  bool    `gorm:"default:false" json:"is_published"`
	IsFeatured   bool    `gorm:"default:false;index" json:"is_featured"`
	TotalSold    int     `gorm:"default:0;index" json:"total_sold"`
	AvgRating    float64 `gorm:"type:decimal(3,2);default:0" json:"avg_rating"`
	ReviewCount  int     `gorm:"default:0" json:"review_count"`

	Category          *Category          `gorm:"foreignKey:CategoryID;references:ID" json:"category,omitempty"`
	Variants          []ProductVariant   `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	Images            []ProductImage     `gorm:"foreignKey:ProductID" json:"images,omitempty"`
	Reviews           []ProductReview    `gorm:"foreignKey:ProductID" json:"-"`
	Wishlists         []Wishlist         `gorm:"foreignKey:ProductID" json:"-"`
	PromotionProducts []PromotionProduct `gorm:"foreignKey:ProductID" json:"-"`
	Carts             []Cart             `gorm:"foreignKey:ProductID" json:"-"`
	OrderItems            []OrderItem            `gorm:"foreignKey:ProductID" json:"-"`
}

func (Product) TableName() string {
	return "products"
}

func (p *Product) BeforeCreate(tx *gorm.DB) (err error) {
	p.Slug = utils.GenerateSlug(p.Name)
	return
}
