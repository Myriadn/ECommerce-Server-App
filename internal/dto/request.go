package dto

type FilterRequest struct {
	Page     int    `form:"page"`
	Limit    int    `form:"limit"`
	SortBy   string `form:"sort_by"`
	Search   string `form:"search"`
	MenuType string `form:"menu_type"`
	Category string `form:"category"`
	Status   string `form:"status"`
	Stock    string `form:"stock"`
	Value    string `form:"value"`
	Piece    string `form:"piece"`
	PriceMin string `form:"price_min"`
	PriceMax string `form:"price_max"`
}

type CreateStaffRequest struct {
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	RoleID string `json:"role_id" binding:"required,uuid"`
}

type UpdateStaffRequest struct {
	Name      string `json:"name"`
	Email     string `json:"email" binding:"omitempty,email"`
	RoleID    string `json:"role_id" binding:"omitempty,uuid"`
	IsActive  *bool  `json:"is_active"`
	AvatarURL string `json:"avatar_url"`
}
