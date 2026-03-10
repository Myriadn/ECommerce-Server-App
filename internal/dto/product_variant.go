package dto

type ProductVariantResponse struct {
	ID              string  `json:"product_variant_id"`
	ProductID       string  `json:"product_id"`
	Name            string  `json:"name"`
	SKU             string  `json:"sku"`
	Stock           int     `json:"stock"`
	PriceAdjustment float64 `json:"price_adjustment"`
	Color           string  `json:"color,omitempty"`
	Size            string  `json:"size,omitempty"`
	Title           string  `json:"title"`
	Type            string  `json:"type"`
	IsActive        bool    `json:"is_active"`
}

type ProductVariantCreate struct {
	Name            string  `json:"name" binding:"required"`
	SKU             string  `json:"sku" binding:"required"`
	Stock           int     `json:"stock" binding:"required,min=0"`
	PriceAdjustment float64 `json:"price_adjustment"`
	Color           string  `json:"color,omitempty"`
	Size            string  `json:"size,omitempty"`
	Title           string  `json:"title" binding:"required"`
	Type            string  `json:"type" binding:"required"`
	IsActive        bool    `json:"is_active"`
}
