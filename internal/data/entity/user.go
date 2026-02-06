package entity

import "time"

type User struct {
	BaseModel
	RoleID       string     `gorm:"type:uuid;not null;index" json:"role_id"`
	Name         string     `gorm:"type:varchar(100);not null" json:"name"`
	Email        string     `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	PasswordHash string     `gorm:"type:varchar(255);not null" json:"-"`
	AvatarURL    string     `gorm:"type:varchar(255)" json:"avatar_url,omitempty"`
	IsActive     bool       `gorm:"default:true" json:"is_active"`
	IsVerified   bool       `gorm:"default:false" json:"is_verified"`
	LastLoginAt  *time.Time `gorm:"type:timestamp" json:"last_login_at,omitempty"`

	Role                *Role                `gorm:"foreignKey:RoleID;references:ID" json:"role,omitempty"`
	Addresses           []Address            `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	Sessions            []Session            `gorm:"foreignKey:UserID" json:"-"`
	PasswordResetTokens []PasswordResetToken `gorm:"foreignKey:UserID" json:"-"`
	Orders              []Order              `gorm:"foreignKey:UserID" json:"-"`
	Carts               []Cart               `gorm:"foreignKey:UserID" json:"-"`
	Wishlists           []Wishlist           `gorm:"foreignKey:UserID" json:"-"`
	ProductReviews      []ProductReview      `gorm:"foreignKey:UserID" json:"-"`
	ActivityLogs        []ActivityLog        `gorm:"foreignKey:UserID" json:"-"`
}

func (User) TableName() string {
	return "users"
}
