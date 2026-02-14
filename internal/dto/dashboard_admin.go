package dto

import "time"

// DTOs for Dashboard
type DashboardSummary struct {
	TotalOrders       int64   `json:"total_orders"`
	TotalRevenue      float64 `json:"total_revenue"`
	TotalUsers        int64   `json:"total_users"`
	TotalProducts     int64   `json:"total_products"`
	PendingOrders     int64   `json:"pending_orders"`
	CompletedOrders   int64   `json:"completed_orders"`
	CancelledOrders   int64   `json:"cancelled_orders"`
	AverageOrderValue float64 `json:"average_order_value"`
	NewUsersToday     int64   `json:"new_users_today"`
	LowStockProducts  int64   `json:"low_stock_products"`
}

type DailySalesSummary struct {
	Date              time.Time `json:"date"`
	TotalOrders       int64     `json:"total_orders"`
	TotalRevenue      float64   `json:"total_revenue"`
	CompletedOrders   int64     `json:"completed_orders"`
	CancelledOrders   int64     `json:"cancelled_orders"`
	AverageOrderValue float64   `json:"average_order_value"`
}

type MonthlySalesSummary struct {
	Year              int              `json:"year"`
	Month             int              `json:"month"`
	TotalOrders       int64            `json:"total_orders"`
	TotalRevenue      float64          `json:"total_revenue"`
	CompletedOrders   int64            `json:"completed_orders"`
	CancelledOrders   int64            `json:"cancelled_orders"`
	AverageOrderValue float64          `json:"average_order_value"`
	DailyBreakdown    []DailyBreakdown `json:"daily_breakdown"`
}

type DailyBreakdown struct {
	Day     int     `json:"day"`
	Orders  int64   `json:"orders"`
	Revenue float64 `json:"revenue"`
}

type TotalRevenue struct {
	TotalRevenue      float64 `json:"total_revenue"`
	CompletedRevenue  float64 `json:"completed_revenue"`
	PendingRevenue    float64 `json:"pending_revenue"`
	TotalOrders       int64   `json:"total_orders"`
	AverageOrderValue float64 `json:"average_order_value"`
}

type BestSellingProduct struct {
	ProductID     string  `json:"product_id"`
	ProductName   string  `json:"product_name"`
	CategoryName  string  `json:"category_name"`
	TotalQuantity int64   `json:"total_quantity"`
	TotalRevenue  float64 `json:"total_revenue"`
	OrderCount    int64   `json:"order_count"`
	AveragePrice  float64 `json:"average_price"`
	ImageURL      string  `json:"image_url"`
}

type MonthlyRevenue struct {
	Month   int     `json:"month"`
	Year    int     `json:"year"`
	Revenue float64 `json:"revenue"`
	Orders  int64   `json:"orders"`
}

type OrderStatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type LowStockProduct struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	VariantID    string `json:"variant_id"`
	VariantName  string `json:"variant_name"`
	SKU          string `json:"sku"`
	Stock        int    `json:"stock"`
	TotalSold    int    `json:"total_sold"`
	CategoryName string `json:"category_name"`
}
