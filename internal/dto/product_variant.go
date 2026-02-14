package dto

type ProductVariantResponse struct {
	ID        string `json:"product_variant_id"`
	ProductID string `json:"product_id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	IsActive  bool   `json:"is_active"`
}

type ProductVariantCreate struct {
	Title    string `json:"title" binding:"required"`
	Type     string `json:"type"`
	IsActive bool   `json:"is_active"`
}
