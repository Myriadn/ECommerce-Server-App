package dto

type CreateBannerRequest struct {
	Title     string  `json:"title" binding:"required,min=3,max=200"`
	Subtitle  string  `json:"subtitle" binding:"max=255"`
	ImageURL  string  `json:"image_url" binding:"required,url"`
	Path      string  `json:"path" binding:"max=255"`
	Sequence  int     `json:"sequence" binding:"min=0"`
	IsActive  bool    `json:"is_active"`
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
}

type UpdateBannerRequest struct {
	Title     string  `json:"title" binding:"omitempty,min=3,max=200"`
	Subtitle  string  `json:"subtitle" binding:"omitempty,max=255"`
	ImageURL  string  `json:"image_url" binding:"omitempty,url"`
	Path      string  `json:"path" binding:"omitempty,max=255"`
	Sequence  *int    `json:"sequence" binding:"omitempty,min=0"`
	IsActive  *bool   `json:"is_active"`
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
}
