package dto

import "time"

// DashboardExportRequest represents the request parameters for exporting dashboard data
type DashboardExportRequest struct {
	Format    string    `form:"format" binding:"required,oneof=csv excel"`
	StartDate time.Time `form:"start_date"`
	EndDate   time.Time `form:"end_date"`
}

// SalesSummaryExport represents sales summary data for export
type SalesSummaryExport struct {
	Date              string  `json:"date"`
	TransactionCount  int     `json:"transaction_count"`
	TotalValue        float64 `json:"total_value"`
	AverageOrderValue float64 `json:"average_order_value"`
}

// RevenueExport represents revenue data for export
type RevenueExport struct {
	Period       string  `json:"period"`
	TotalRevenue float64 `json:"total_revenue"`
	OrderCount   int     `json:"order_count"`
	Growth       float64 `json:"growth"`
}

// BestSellingProductExport represents best selling product data for export
type BestSellingProductExport struct {
	ProductName  string  `json:"product_name"`
	SKU          string  `json:"sku"`
	Category     string  `json:"category"`
	QuantitySold int     `json:"quantity_sold"`
	Revenue      float64 `json:"revenue"`
	OrderCount   int     `json:"order_count"`
}

// DashboardExportData aggregates all dashboard data for export
type DashboardExportData struct {
	SalesSummary        []SalesSummaryExport       `json:"sales_summary"`
	Revenue             RevenueExport              `json:"revenue"`
	BestSellingProducts []BestSellingProductExport `json:"best_selling_products"`
	ExportedAt          time.Time                  `json:"exported_at"`
	StartDate           time.Time                  `json:"start_date"`
	EndDate             time.Time                  `json:"end_date"`
}

// OrderStatusExport represents order status distribution for export
type OrderStatusExport struct {
	Status     string  `json:"status"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// CategoryPerformanceExport represents category performance data
type CategoryPerformanceExport struct {
	CategoryName string  `json:"category_name"`
	ProductCount int     `json:"product_count"`
	TotalRevenue float64 `json:"total_revenue"`
	OrderCount   int     `json:"order_count"`
}
