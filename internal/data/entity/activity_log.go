package entity

import "time"

type ActivityLog struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      string    `gorm:"type:uuid;index" json:"user_id,omitempty"`
	EntityType  string    `gorm:"type:varchar(50);not null;index" json:"entity_type"`
	EntityID    string    `gorm:"type:uuid;index" json:"entity_id,omitempty"`
	Action      string    `gorm:"type:varchar(50);not null;index" json:"action"`
	OldValues   string    `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues   string    `gorm:"type:jsonb" json:"new_values,omitempty"`
	IPAddress   string    `gorm:"type:inet" json:"ip_address,omitempty"`
	UserAgent   string    `gorm:"type:text" json:"user_agent,omitempty"`
	DeviceName  string    `gorm:"type:varchar(100)" json:"device_name,omitempty"`
	Location    string    `gorm:"type:varchar(100)" json:"location,omitempty"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	CreatedAt   time.Time `gorm:"autoCreateTime;index" json:"created_at"`

	User *User `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
}

func (ActivityLog) TableName() string {
	return "activity_logs"
}
