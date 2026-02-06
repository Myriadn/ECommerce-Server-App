package entity

type Address struct {
	BaseModel
	UserID        string `gorm:"type:uuid;not null;index" json:"user_id"`
	Label         string `gorm:"type:varchar(50)" json:"label"`
	RecipientName string `gorm:"type:varchar(100);not null" json:"recipient_name"`
	PhoneNumber   string `gorm:"type:varchar(20);not null" json:"phone_number"`
	FullAddress   string `gorm:"type:text;not null" json:"full_address"`
	City          string `gorm:"type:varchar(100);not null" json:"city"`
	Province      string `gorm:"type:varchar(100)" json:"province"`
	PostalCode    string `gorm:"type:varchar(10);not null" json:"postal_code"`
	IsDefault     bool   `gorm:"default:false" json:"is_default"`

	User   *User   `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Orders []Order `gorm:"foreignKey:AddressID" json:"-"`
}

func (Address) TableName() string {
	return "addresses"
}
