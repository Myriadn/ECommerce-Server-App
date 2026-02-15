package dto

type CreatePromotionRequest struct {
	Name          string   `json:"name" binding:"required,min=3,max=200"`
	Code          string   `json:"code" binding:"omitempty,min=3,max=50"`
	Type          string   `json:"type" binding:"required,oneof=percentage fixed"`
	Scope         string   `json:"scope" binding:"required,oneof=global product category"`
	DiscountValue float64  `json:"discount_value" binding:"required,gt=0"`
	MinPurchase   float64  `json:"min_purchase" binding:"gte=0"`
	MaxDiscount   float64  `json:"max_discount" binding:"gte=0"`
	UsageLimit    int      `json:"usage_limit" binding:"gte=0"`
	UsagePerUser  int      `json:"usage_per_user" binding:"gte=1"`
	IsActive      bool     `json:"is_active"`
	StartDate     string   `json:"start_date" binding:"required"`
	EndDate       string   `json:"end_date" binding:"required"`
	ProductIDs    []string `json:"product_ids" binding:"omitempty,dive,uuid"`
}

type UpdatePromotionRequest struct {
	Name          string   `json:"name" binding:"omitempty,min=3,max=200"`
	Code          string   `json:"code" binding:"omitempty,min=3,max=50"`
	Type          string   `json:"type" binding:"omitempty,oneof=percentage fixed"`
	Scope         string   `json:"scope" binding:"omitempty,oneof=global product category"`
	DiscountValue float64  `json:"discount_value" binding:"omitempty,gt=0"`
	MinPurchase   *float64 `json:"min_purchase" binding:"omitempty,gte=0"`
	MaxDiscount   *float64 `json:"max_discount" binding:"omitempty,gte=0"`
	UsageLimit    *int     `json:"usage_limit" binding:"omitempty,gte=0"`
	UsagePerUser  *int     `json:"usage_per_user" binding:"omitempty,gte=1"`
	IsActive      *bool    `json:"is_active"`
	StartDate     string   `json:"start_date"`
	EndDate       string   `json:"end_date"`
	ProductIDs    []string `json:"product_ids" binding:"omitempty,dive,uuid"`
}

type AddProductsToPromotionRequest struct {
	ProductIDs []string `json:"product_ids" binding:"required,min=1,dive,uuid"`
}

type RemoveProductsFromPromotionRequest struct {
	ProductIDs []string `json:"product_ids" binding:"required,min=1,dive,uuid"`
}
