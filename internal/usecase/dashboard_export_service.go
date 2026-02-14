package usecase

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
)

// DashboardExportService handles dashboard data export operations
type DashboardExportService struct{}

// NewDashboardExportService creates a new instance of DashboardExportService
func NewDashboardExportService() *DashboardExportService {
	return &DashboardExportService{}
}

// GetExportData generates mock dashboard data for export
func (s *DashboardExportService) GetExportData(ctx context.Context, startDate, endDate time.Time) (*dto.DashboardExportData, error) {
	// Generate mock data
	salesSummary := s.generateMockSalesSummary(startDate, endDate)
	revenue := s.generateMockRevenue(startDate, endDate)
	bestSellingProducts := s.generateMockBestSellingProducts()

	return &dto.DashboardExportData{
		SalesSummary:        salesSummary,
		Revenue:             revenue,
		BestSellingProducts: bestSellingProducts,
		ExportedAt:          time.Now(),
		StartDate:           startDate,
		EndDate:             endDate,
	}, nil
}

// generateMockSalesSummary creates mock sales summary data
func (s *DashboardExportService) generateMockSalesSummary(startDate, endDate time.Time) []dto.SalesSummaryExport {
	var summaries []dto.SalesSummaryExport

	// Generate data for each day in the range
	currentDate := startDate
	for currentDate.Before(endDate) || currentDate.Equal(endDate) {
		// Random transaction count between 10 and 100
		transactionCount := rand.Intn(91) + 10

		// Random total value between 1000 and 50000
		totalValue := float64(rand.Intn(49000)+1000) + rand.Float64()*1000

		// Calculate average order value
		avgOrderValue := totalValue / float64(transactionCount)

		summaries = append(summaries, dto.SalesSummaryExport{
			Date:              currentDate.Format("2006-01-02"),
			TransactionCount:  transactionCount,
			TotalValue:        totalValue,
			AverageOrderValue: avgOrderValue,
		})

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	return summaries
}

// generateMockRevenue creates mock revenue data
func (s *DashboardExportService) generateMockRevenue(startDate, endDate time.Time) dto.RevenueExport {
	// Calculate total days
	days := int(endDate.Sub(startDate).Hours() / 24)
	if days < 1 {
		days = 1
	}

	// Random order count based on days
	orderCount := (rand.Intn(50) + 20) * days

	// Random total revenue
	totalRevenue := float64(orderCount) * (float64(rand.Intn(300)+100) + rand.Float64()*100)

	// Random growth percentage between -20% and +50%
	growth := (rand.Float64() * 70) - 20

	period := fmt.Sprintf("%s to %s", startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))

	return dto.RevenueExport{
		Period:       period,
		TotalRevenue: totalRevenue,
		OrderCount:   orderCount,
		Growth:       growth,
	}
}

// generateMockBestSellingProducts creates mock best selling products data
func (s *DashboardExportService) generateMockBestSellingProducts() []dto.BestSellingProductExport {
	products := []struct {
		name     string
		sku      string
		category string
	}{
		{"iPhone 15 Pro Max 256GB", "IPH-15PM-256", "Electronics"},
		{"Samsung Galaxy S24 Ultra", "SAM-S24U-512", "Electronics"},
		{"MacBook Pro 14 M3", "MBP-14-M3-16", "Computers"},
		{"Sony WH-1000XM5 Headphones", "SNY-WH1000XM5", "Audio"},
		{"Apple Watch Series 9", "APW-S9-45MM", "Wearables"},
		{"Dell XPS 15 Laptop", "DLL-XPS15-32", "Computers"},
		{"iPad Air M2", "IPD-AIR-M2-256", "Tablets"},
		{"AirPods Pro 2nd Gen", "APP-PRO2-USB", "Audio"},
		{"Samsung 55\" QLED TV", "SAM-Q70C-55", "Electronics"},
		{"Logitech MX Master 3S", "LOG-MXM3S-BLK", "Accessories"},
		{"Nike Air Max 2024", "NKE-AM2024-10", "Footwear"},
		{"Adidas Ultraboost 23", "ADS-UB23-10", "Footwear"},
		{"The North Face Jacket", "TNF-JKT-M-BLK", "Apparel"},
		{"Levi's 501 Original Jeans", "LEV-501-32-34", "Apparel"},
		{"Ray-Ban Aviator Sunglasses", "RB-AV-3025-GLD", "Accessories"},
	}

	var bestSelling []dto.BestSellingProductExport

	// Select random 10 products
	selectedCount := 10
	if len(products) < selectedCount {
		selectedCount = len(products)
	}

	// Shuffle and select
	rand.Shuffle(len(products), func(i, j int) {
		products[i], products[j] = products[j], products[i]
	})

	for i := 0; i < selectedCount; i++ {
		product := products[i]

		// Generate decreasing quantities for ranking
		quantitySold := rand.Intn(100) + (200 - (i * 15))

		// Random price between 50 and 2000
		avgPrice := float64(rand.Intn(1950)+50) + rand.Float64()*50
		revenue := float64(quantitySold) * avgPrice

		// Order count is less than or equal to quantity sold
		orderCount := quantitySold - rand.Intn(quantitySold/3)
		if orderCount < 1 {
			orderCount = 1
		}

		bestSelling = append(bestSelling, dto.BestSellingProductExport{
			ProductName:  product.name,
			SKU:          product.sku,
			Category:     product.category,
			QuantitySold: quantitySold,
			Revenue:      revenue,
			OrderCount:   orderCount,
		})
	}

	return bestSelling
}
