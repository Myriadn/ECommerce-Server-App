package dto

type CategoryResponse struct {
	ID          string `json:"category_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url"`
	IsActive    bool   `json:"is_active"`
}

type CategoryCreateRequest struct {
	Name        string `json:"name" binding:"required,min=3"`
	Description string `json:"description" binding:"required"`
	IconURL     string `json:"icon_url" binding:"required"`
}

type CategoryUpdateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url"`
	IsActive    *bool   `json:"is_active"`
}