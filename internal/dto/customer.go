package dto

type AddressRequest struct {
	Label         string `json:"label" binding:"required"`
	RecipientName string `json:"recipient_name" binding:"required"`
	PhoneNumber   string `json:"phone_number" binding:"required"`
	City          string `json:"city" binding:"required"`
	Province      string `json:"province"`
	PostalCode    string `json:"postal_code" binding:"required"`
	FullAddress   string `json:"full_address" binding:"required"`
	IsDefault     *bool  `json:"is_default"`
}

type AddressUpdate struct {
	Label         string `json:"label"`
	RecipientName string `json:"recipient_name"`
	PhoneNumber   string `json:"phone_number"`
	City          string `json:"city"`
	Province      string `json:"province"`
	PostalCode    string `json:"postal_code"`
	FullAddress   string `json:"full_address"`
	IsDefault     *bool  `json:"is_default"`
}

type AddressResponse struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	RecipientName string `json:"recipient_name"`
	PhoneNumber   string `json:"phone_number"`
	FullAddress   string `json:"full_address"`
	City          string `json:"city"`
	IsDefault     bool   `json:"is_default"`
}

type CartItemResponse struct {
	CartID      string  `json:"cart_id"`
	VariantID   string  `json:"variant_id"`
	ProductName string  `json:"product_name"`
	VariantName string  `json:"variant_name"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
	SubTotal    float64 `json:"sub_total"`
	ImageURL    string  `json:"image_url"`
}

type CheckoutPreviewResponse struct {
	Items          []CartItemResponse `json:"items"`
	TotalItems     int                `json:"total_items"`
	TotalWeight    float64            `json:"total_weight"`
	SubTotal       float64            `json:"sub_total"`
	ShippingCost   float64            `json:"shipping_cost"`
	DiscountAmount float64            `json:"discount_amount"`
	FinalAmount    float64            `json:"final_amount"`
}

type CreateOrderRequest struct {
	AddressID       string `json:"address_id" binding:"required"`
	PaymentMethodID string `json:"payment_method_id" binding:"required"` // UUID of payment method
	Notes           string `json:"notes"`
}
