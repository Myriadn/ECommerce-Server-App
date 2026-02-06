package entity

import "time"

type Promotion struct {
	BaseModel
	Name          string    `gorm:"type:varchar(200);not null" json:"name"`
	Code          string    `gorm:"type:varchar(50);uniqueIndex" json:"code,omitempty"`
	Type          string    `gorm:"type:varchar(50);not null" json:"type"`
	Scope         string    `gorm:"type:varchar(50);not null" json:"scope"`
	DiscountValue float64   `gorm:"type:decimal(15,2);not null" json:"discount_value"`
	MinPurchase   float64   `gorm:"type:decimal(15,2);default:0" json:"min_purchase"`
	MaxDiscount   float64   `gorm:"type:decimal(15,2)" json:"max_discount,omitempty"`
	UsageLimit    int       `gorm:"default:0" json:"usage_limit"`
	UsagePerUser  int       `gorm:"default:1" json:"usage_per_user"`
	UsageCount    int       `gorm:"default:0" json:"usage_count"`
	IsActive      bool      `gorm:"default:true" json:"is_active"`
	StartDate     time.Time `gorm:"type:timestamp;not null" json:"start_date"`
	EndDate       time.Time `gorm:"type:timestamp;not null" json:"end_date"`

	PromotionProducts []PromotionProduct `gorm:"foreignKey:PromotionID" json:"-"`
	Orders            []Order            `gorm:"foreignKey:PromotionID" json:"-"`
}

func (Promotion) TableName() string {
	return "promotions"
}
