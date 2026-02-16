package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentMethod struct {
	ID          string         `gorm:"type:uuid;primaryKey" json:"id"`
	Code        string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	IconURL     string         `gorm:"type:varchar(255)" json:"icon_url"`
	IsActive    bool           `gorm:"default:true;not null" json:"is_active"`
	Sequence    int            `gorm:"default:0;not null" json:"sequence"`
	CreatedAt   time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

func (PaymentMethod) TableName() string {
	return "payment_methods"
}

func (pm *PaymentMethod) BeforeCreate(tx *gorm.DB) error {
	if pm.ID == "" {
		pm.ID = uuid.New().String()
	}
	pm.CreatedAt = time.Now()
	pm.UpdatedAt = time.Now()
	return nil
}

func (pm *PaymentMethod) BeforeUpdate(tx *gorm.DB) error {
	pm.UpdatedAt = time.Now()
	return nil
}
