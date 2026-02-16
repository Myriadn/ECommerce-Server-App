package dto

type OrderListResponse struct {
	ID            string  `json:"id"`
	OrderNumber   string  `json:"order_number"`
	UserName      string  `json:"user_name"`
	Address       string  `json:"address"`
	PaymentMethod string  `json:"payment_method"`
	FinalAmount   float64 `json:"final_amount"`
	Status        string  `json:"status_order"`
}

type OrderDetailResponse struct {
	ID             string              `json:"id"`
	OrderNumber    string              `json:"order_number"`
	Address        string              `json:"address"`
	PaymentMethod  string              `json:"payment_method"`
	Status         string              `json:"status_order"`
	TrackingNumber string              `json:"tracking_number,omitempty"`
	SubTotal       float64             `json:"sub_total"`
	Items          []OrderItemResponse `json:"items"`
}

type OrderItemResponse struct {
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"amount"`
	UnitPrice   float64 `json:"unit_price"`
	TotalPrice  float64 `json:"total_price"`
}

type ProcessOrderRequest struct {
	TrackingNumber string `json:"tracking_number"`
}

type CancelOrderRequest struct {
	CancelReason string `json:"cancel_reason"`
}