package dto

import "time"

type PromotionResponse struct {
	ID            string                  `json:"id"`
	Name          string                  `json:"name"`
	Code          string                  `json:"code,omitempty"`
	Type          string                  `json:"type"`
	Scope         string                  `json:"scope"`
	DiscountValue float64                 `json:"discount_value"`
	MinPurchase   float64                 `json:"min_purchase"`
	MaxDiscount   float64                 `json:"max_discount"`
	UsageLimit    int                     `json:"usage_limit"`
	UsagePerUser  int                     `json:"usage_per_user"`
	UsageCount    int                     `json:"usage_count"`
	IsActive      bool                    `json:"is_active"`
	StartDate     time.Time               `json:"start_date"`
	EndDate       time.Time               `json:"end_date"`
	Products      []PromotionProductShort `json:"products,omitempty"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

type PromotionProductShort struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	SKU      string  `json:"sku"`
	Price    float64 `json:"price"`
	ImageURL string  `json:"image_url,omitempty"`
}

type PromotionListResponse struct {
	Data       []PromotionResponse `json:"data"`
	Pagination PaginationMeta      `json:"pagination"`
}

type ProductWithDiscountResponse struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	SKU             string              `json:"sku"`
	Slug            string              `json:"slug"`
	Description     string              `json:"description"`
	OriginalPrice   float64             `json:"original_price"`
	DiscountedPrice float64             `json:"discounted_price"`
	DiscountAmount  float64             `json:"discount_amount"`
	DiscountType    string              `json:"discount_type"`
	DiscountValue   float64             `json:"discount_value"`
	CategoryID      string              `json:"category_id"`
	IsPublished     bool                `json:"is_published"`
	IsFeatured      bool                `json:"is_featured"`
	TotalSold       int                 `json:"total_sold"`
	AvgRating       float64             `json:"avg_rating"`
	ReviewCount     int                 `json:"review_count"`
	Images          []ProductImageShort `json:"images,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type ProductImageShort struct {
	ID        string `json:"id"`
	ImageURL  string `json:"image_url"`
	IsPrimary bool   `json:"is_primary"`
}
