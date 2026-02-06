package entity

import "time"

type Banner struct {
	BaseModel
	Title     string     `gorm:"type:varchar(200);not null" json:"title"`
	Subtitle  string     `gorm:"type:varchar(255)" json:"subtitle,omitempty"`
	ImageURL  string     `gorm:"type:varchar(255);not null" json:"image_url"`
	Path      string     `gorm:"type:varchar(255)" json:"path,omitempty"`
	Sequence  int        `gorm:"default:0" json:"sequence"`
	IsActive  bool       `gorm:"default:true" json:"is_active"`
	StartDate *time.Time `gorm:"type:timestamp" json:"start_date,omitempty"`
	EndDate   *time.Time `gorm:"type:timestamp" json:"end_date,omitempty"`
}

func (Banner) TableName() string {
	return "banners"
}
