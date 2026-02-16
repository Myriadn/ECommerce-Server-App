package entity

import "time"

type Order struct {
	BaseModel
	OrderNumber           string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"order_number"`
	UserID                string     `gorm:"type:uuid;not null;index" json:"user_id"`
	AddressID             string     `gorm:"type:uuid;not null" json:"address_id"`
	PromotionID           *string    `gorm:"type:uuid;index" json:"promotion_id,omitempty"`
	PromotionCodeSnapshot *string    `gorm:"type:varchar(50)" json:"promotion_code_snapshot,omitempty"`
	Subtotal              float64    `gorm:"type:decimal(15,2);not null" json:"subtotal"`
	DiscountAmount        float64    `gorm:"type:decimal(15,2);default:0" json:"discount_amount"`
	ShippingCost          float64    `gorm:"type:decimal(15,2);default:0" json:"shipping_cost"`
	FinalAmount           float64    `gorm:"type:decimal(15,2);not null" json:"final_amount"`
	Status                string     `gorm:"type:varchar(50);not null;index" json:"status"`
	PaymentMethodID       string     `gorm:"type:uuid;not null;index" json:"payment_method_id"`
	PaymentStatus         string     `gorm:"type:varchar(50);not null" json:"payment_status"`
	PaymentURL            *string    `gorm:"type:varchar(255)" json:"payment_url,omitempty"`
	TrackingNumber        *string    `gorm:"type:varchar(100)" json:"tracking_number,omitempty"`
	ShippingCarrier       *string    `gorm:"type:varchar(100)" json:"shipping_carrier,omitempty"`
	Notes                 *string    `gorm:"type:text" json:"notes,omitempty"`
	CancelReason          *string    `gorm:"type:text" json:"cancel_reason,omitempty"`
	PaidAt                *time.Time `gorm:"type:timestamp" json:"paid_at,omitempty"`
	ShippedAt             *time.Time `gorm:"type:timestamp" json:"shipped_at,omitempty"`
	DeliveredAt           *time.Time `gorm:"type:timestamp" json:"delivered_at,omitempty"`

	User          *User          `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"`
	Address       *Address       `gorm:"foreignKey:AddressID;references:ID" json:"address,omitempty"`
	Promotion     *Promotion     `gorm:"foreignKey:PromotionID;references:ID" json:"promotion,omitempty"`
	PaymentMethod *PaymentMethod `gorm:"foreignKey:PaymentMethodID;references:ID" json:"payment_method,omitempty"`
	Items         []OrderItem    `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}
