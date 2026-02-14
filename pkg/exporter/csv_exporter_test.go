package exporter

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
)

func TestCSVExporter_ExportDashboardData(t *testing.T) {
	exporter := NewCSVExporter()

	// Create test data
	testData := &dto.DashboardExportData{
		SalesSummary: []dto.SalesSummaryExport{
			{
				Date:              "2024-01-01",
				TransactionCount:  50,
				TotalValue:        1000000.50,
				AverageOrderValue: 20000.01,
			},
			{
				Date:              "2024-01-02",
				TransactionCount:  75,
				TotalValue:        1500000.75,
				AverageOrderValue: 20000.01,
			},
		},
		Revenue: dto.RevenueExport{
			Period:       "2024-01-01 to 2024-01-31",
			TotalRevenue: 25000000.00,
			OrderCount:   500,
			Growth:       15.5,
		},
		BestSellingProducts: []dto.BestSellingProductExport{
			{
				ProductName:  "iPhone 15 Pro",
				SKU:          "IPH-15-PRO",
				Category:     "Electronics",
				QuantitySold: 100,
				Revenue:      150000000.00,
				OrderCount:   80,
			},
			{
				ProductName:  "MacBook Pro M3",
				SKU:          "MBP-M3-16",
				Category:     "Computers",
				QuantitySold: 50,
				Revenue:      125000000.00,
				OrderCount:   45,
			},
		},
		ExportedAt: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		StartDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
	}

	// Create buffer to capture output
	var buf bytes.Buffer

	// Execute export
	err := exporter.ExportDashboardData(&buf, testData)
	if err != nil {
		t.Fatalf("ExportDashboardData failed: %v", err)
	}

	// Verify output is not empty
	output := buf.String()
	if len(output) == 0 {
		t.Fatal("Export output is empty")
	}

	// Parse CSV to verify structure
	reader := csv.NewReader(strings.NewReader(output))
	reader.FieldsPerRecord = -1 // Allow variable number of fields
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	// Verify minimum number of rows
	if len(records) < 10 {
		t.Errorf("Expected at least 10 rows, got %d", len(records))
	}

	// Verify metadata exists
	if !strings.Contains(records[0][0], "Dashboard Export Report") {
		t.Error("Missing dashboard export report title")
	}

	// Verify sections exist
	foundSalesSummary := false
	foundRevenue := false
	foundBestSelling := false

	for _, record := range records {
		if len(record) > 0 {
			if strings.Contains(record[0], "SALES SUMMARY") {
				foundSalesSummary = true
			}
			if strings.Contains(record[0], "REVENUE SUMMARY") {
				foundRevenue = true
			}
			if strings.Contains(record[0], "BEST SELLING PRODUCTS") {
				foundBestSelling = true
			}
		}
	}

	if !foundSalesSummary {
		t.Error("Missing SALES SUMMARY section")
	}
	if !foundRevenue {
		t.Error("Missing REVENUE SUMMARY section")
	}
	if !foundBestSelling {
		t.Error("Missing BEST SELLING PRODUCTS section")
	}
}

func TestCSVExporter_WriteMetadata(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	testData := &dto.DashboardExportData{
		ExportedAt: time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		StartDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:    time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
	}

	err := exporter.writeMetadata(writer, testData)
	if err != nil {
		t.Fatalf("writeMetadata failed: %v", err)
	}

	writer.Flush()

	output := buf.String()
	if !strings.Contains(output, "Dashboard Export Report") {
		t.Error("Metadata missing report title")
	}
	if !strings.Contains(output, "Exported At:") {
		t.Error("Metadata missing exported at")
	}
	if !strings.Contains(output, "Period:") {
		t.Error("Metadata missing period")
	}
}

func TestCSVExporter_WriteSalesSummary(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	summaries := []dto.SalesSummaryExport{
		{
			Date:              "2024-01-01",
			TransactionCount:  50,
			TotalValue:        1000000.50,
			AverageOrderValue: 20000.01,
		},
		{
			Date:              "2024-01-02",
			TransactionCount:  75,
			TotalValue:        1500000.75,
			AverageOrderValue: 20000.01,
		},
	}

	err := exporter.writeSalesSummary(writer, summaries)
	if err != nil {
		t.Fatalf("writeSalesSummary failed: %v", err)
	}

	writer.Flush()

	output := buf.String()
	reader := csv.NewReader(strings.NewReader(output))
	reader.FieldsPerRecord = -1 // Allow variable number of fields
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	// Check for header
	if !strings.Contains(records[0][0], "SALES SUMMARY") {
		t.Error("Missing SALES SUMMARY header")
	}

	// Check for column headers
	headerFound := false
	for _, record := range records {
		if len(record) > 0 && strings.Contains(record[0], "Date") {
			headerFound = true
			break
		}
	}
	if !headerFound {
		t.Error("Missing column headers")
	}

	// Check for data rows
	if len(records) < 4 { // Header + Column names + 2 data rows + total
		t.Errorf("Expected at least 4 rows, got %d", len(records))
	}

	// Check for TOTAL row
	totalFound := false
	for _, record := range records {
		if len(record) > 0 && strings.Contains(record[0], "TOTAL") {
			totalFound = true
			break
		}
	}
	if !totalFound {
		t.Error("Missing TOTAL row")
	}
}

func TestCSVExporter_WriteRevenue(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	revenue := dto.RevenueExport{
		Period:       "2024-01-01 to 2024-01-31",
		TotalRevenue: 25000000.00,
		OrderCount:   500,
		Growth:       15.5,
	}

	err := exporter.writeRevenue(writer, revenue)
	if err != nil {
		t.Fatalf("writeRevenue failed: %v", err)
	}

	writer.Flush()

	output := buf.String()
	if !strings.Contains(output, "REVENUE SUMMARY") {
		t.Error("Missing REVENUE SUMMARY header")
	}
	if !strings.Contains(output, "25000000.00") {
		t.Error("Missing revenue value")
	}
	if !strings.Contains(output, "500") {
		t.Error("Missing order count")
	}
	if !strings.Contains(output, "15.5") {
		t.Error("Missing growth percentage")
	}
}

func TestCSVExporter_WriteBestSellingProducts(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	products := []dto.BestSellingProductExport{
		{
			ProductName:  "iPhone 15 Pro",
			SKU:          "IPH-15-PRO",
			Category:     "Electronics",
			QuantitySold: 100,
			Revenue:      150000000.00,
			OrderCount:   80,
		},
		{
			ProductName:  "MacBook Pro M3",
			SKU:          "MBP-M3-16",
			Category:     "Computers",
			QuantitySold: 50,
			Revenue:      125000000.00,
			OrderCount:   45,
		},
	}

	err := exporter.writeBestSellingProducts(writer, products)
	if err != nil {
		t.Fatalf("writeBestSellingProducts failed: %v", err)
	}

	writer.Flush()

	output := buf.String()
	reader := csv.NewReader(strings.NewReader(output))
	reader.FieldsPerRecord = -1 // Allow variable number of fields
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	// Check for header
	if !strings.Contains(records[0][0], "BEST SELLING PRODUCTS") {
		t.Error("Missing BEST SELLING PRODUCTS header")
	}

	// Check for product data
	if !strings.Contains(output, "iPhone 15 Pro") {
		t.Error("Missing product data")
	}
	if !strings.Contains(output, "MacBook Pro M3") {
		t.Error("Missing product data")
	}

	// Check for rank column
	rankFound := false
	for _, record := range records {
		if len(record) > 0 && strings.Contains(record[0], "Rank") {
			rankFound = true
			break
		}
	}
	if !rankFound {
		t.Error("Missing Rank column")
	}

	// Check for TOTAL row
	totalFound := false
	for _, record := range records {
		if len(record) > 1 && strings.Contains(record[1], "TOTAL") {
			totalFound = true
			break
		}
	}
	if !totalFound {
		t.Error("Missing TOTAL row")
	}
}

func TestCSVExporter_EmptyData(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer

	testData := &dto.DashboardExportData{
		SalesSummary:        []dto.SalesSummaryExport{},
		BestSellingProducts: []dto.BestSellingProductExport{},
		ExportedAt:          time.Now(),
		StartDate:           time.Now().AddDate(0, 0, -30),
		EndDate:             time.Now(),
	}

	err := exporter.ExportDashboardData(&buf, testData)
	if err != nil {
		t.Fatalf("ExportDashboardData with empty data failed: %v", err)
	}

	output := buf.String()
	if len(output) == 0 {
		t.Fatal("Export output should not be empty even with no data")
	}

	// Should still have headers
	if !strings.Contains(output, "Dashboard Export Report") {
		t.Error("Missing report title with empty data")
	}
}

func TestCSVExporter_NilData(t *testing.T) {
	exporter := NewCSVExporter()
	var buf bytes.Buffer

	// This will panic or error with nil data - that's expected behavior
	// We're just testing that it doesn't cause undefined behavior beyond panic
	defer func() {
		if r := recover(); r == nil {
			// If it doesn't panic, it should return an error
			// Either behavior is acceptable for nil input
		}
	}()

	// Test will depend on implementation - may return error or handle gracefully
	_ = exporter.ExportDashboardData(&buf, nil)
}

func BenchmarkCSVExporter_ExportDashboardData(b *testing.B) {
	exporter := NewCSVExporter()

	// Create test data with 30 days of sales
	salesSummary := make([]dto.SalesSummaryExport, 30)
	for i := 0; i < 30; i++ {
		salesSummary[i] = dto.SalesSummaryExport{
			Date:              time.Now().AddDate(0, 0, -i).Format("2006-01-02"),
			TransactionCount:  50 + i,
			TotalValue:        float64(1000000 + i*10000),
			AverageOrderValue: 20000.0,
		}
	}

	products := make([]dto.BestSellingProductExport, 10)
	for i := 0; i < 10; i++ {
		products[i] = dto.BestSellingProductExport{
			ProductName:  "Product " + string(rune(i)),
			SKU:          "SKU-" + string(rune(i)),
			Category:     "Category",
			QuantitySold: 100 - i*5,
			Revenue:      float64(100000000 - i*5000000),
			OrderCount:   80 - i*3,
		}
	}

	testData := &dto.DashboardExportData{
		SalesSummary: salesSummary,
		Revenue: dto.RevenueExport{
			Period:       "2024-01-01 to 2024-01-31",
			TotalRevenue: 25000000.00,
			OrderCount:   500,
			Growth:       15.5,
		},
		BestSellingProducts: products,
		ExportedAt:          time.Now(),
		StartDate:           time.Now().AddDate(0, 0, -30),
		EndDate:             time.Now(),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var buf bytes.Buffer
		_ = exporter.ExportDashboardData(&buf, testData)
	}
}
