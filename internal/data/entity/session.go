package entity

import "time"

type Session struct {
	ID             string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         string    `gorm:"type:uuid;not null;index" json:"user_id"`
	TokenHash      string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"`
	IPAddress      string    `gorm:"type:inet" json:"ip_address"`
	IsActive       bool      `gorm:"default:true" json:"is_active"`
	ExpiresAt      time.Time `gorm:"type:timestamp;not null;index" json:"expires_at"`
	LastActivityAt time.Time `gorm:"type:timestamp;default:CURRENT_TIMESTAMP" json:"last_activity_at"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`

	User *User `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

func (Session) TableName() string {
	return "sessions"
}
