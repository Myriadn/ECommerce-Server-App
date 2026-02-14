package dto

type ProductResponse struct {
	ID          string  `json:"product_id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	CategoryID  string  `json:"category_id"`
	Category    string  `json:"category"`
	SKU         string  `json:"sku_product"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	IsPublished bool    `json:"is_published"`
	IsFeatured  bool    `json:"is_featured"`

	TotalSold   int     `json:"total_sold"`
	AvgRating   float64 `json:"avg_rating"`
	ReviewCount int     `json:"review_count"`

	Variants []ProductVariantResponse `json:"variants"`
	Images   []ProductImageResponse   `json:"images"`
}

type ProductCreateRequest struct {
	Name        string  `json:"name" binding:"required,min=3"`
	CategoryID  string  `json:"category_id" binding:"required"`
	SKU         string  `json:"sku" binding:"required,min=3"`
	Stock       int     `json:"stock" binding:"required,min=0"`
	Description string  `json:"description" binding:"required"`
	BasePrice   float64 `json:"base_price" binding:"required,min=0"`
	IsPublished bool    `json:"is_published"`
}

type ProductUpdateRequest struct {
	Name        string   `json:"name"`
	CategoryID  string   `json:"category_id"`
	SKU         string   `json:"sku"`
	Stock       *int     `json:"stock"`
	Description string   `json:"description"`
	BasePrice   *float64 `json:"base_price"`
	IsPublished *bool    `json:"is_published"`
	IsFeatured  *bool    `json:"is_featured"`
}
