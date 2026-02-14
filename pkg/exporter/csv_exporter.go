package exporter

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
)

// CSVExporter handles CSV export operations
type CSVExporter struct{}

// NewCSVExporter creates a new instance of CSVExporter
func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

// ExportDashboardData exports dashboard data to CSV format
func (e *CSVExporter) ExportDashboardData(writer io.Writer, data *dto.DashboardExportData) error {
	csvWriter := csv.NewWriter(writer)
	defer csvWriter.Flush()

	// Write metadata
	if err := e.writeMetadata(csvWriter, data); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	// Add empty row as separator
	if err := csvWriter.Write([]string{}); err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	// Write Sales Summary section
	if err := e.writeSalesSummary(csvWriter, data.SalesSummary); err != nil {
		return fmt.Errorf("failed to write sales summary: %w", err)
	}

	// Add empty row as separator
	if err := csvWriter.Write([]string{}); err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	// Write Revenue section
	if err := e.writeRevenue(csvWriter, data.Revenue); err != nil {
		return fmt.Errorf("failed to write revenue: %w", err)
	}

	// Add empty row as separator
	if err := csvWriter.Write([]string{}); err != nil {
		return fmt.Errorf("failed to write separator: %w", err)
	}

	// Write Best Selling Products section
	if err := e.writeBestSellingProducts(csvWriter, data.BestSellingProducts); err != nil {
		return fmt.Errorf("failed to write best selling products: %w", err)
	}

	return nil
}

// writeMetadata writes export metadata
func (e *CSVExporter) writeMetadata(writer *csv.Writer, data *dto.DashboardExportData) error {
	// Title
	if err := writer.Write([]string{"Dashboard Export Report"}); err != nil {
		return err
	}

	// Export date
	if err := writer.Write([]string{"Exported At:", data.ExportedAt.Format("2006-01-02 15:04:05")}); err != nil {
		return err
	}

	// Date range
	if err := writer.Write([]string{"Period:", fmt.Sprintf("%s to %s",
		data.StartDate.Format("2006-01-02"),
		data.EndDate.Format("2006-01-02"))}); err != nil {
		return err
	}

	return nil
}

// writeSalesSummary writes sales summary data
func (e *CSVExporter) writeSalesSummary(writer *csv.Writer, summaries []dto.SalesSummaryExport) error {
	// Section title
	if err := writer.Write([]string{"SALES SUMMARY"}); err != nil {
		return err
	}

	// Header row
	header := []string{"Date", "Transaction Count", "Total Value (Rp)", "Average Order Value (Rp)"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Data rows
	for _, summary := range summaries {
		row := []string{
			summary.Date,
			strconv.Itoa(summary.TransactionCount),
			fmt.Sprintf("%.2f", summary.TotalValue),
			fmt.Sprintf("%.2f", summary.AverageOrderValue),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	// Calculate totals
	var totalTransactions int
	var totalValue float64
	for _, summary := range summaries {
		totalTransactions += summary.TransactionCount
		totalValue += summary.TotalValue
	}

	avgOverall := float64(0)
	if totalTransactions > 0 {
		avgOverall = totalValue / float64(totalTransactions)
	}

	// Write summary row
	if err := writer.Write([]string{}); err != nil {
		return err
	}
	totalRow := []string{
		"TOTAL",
		strconv.Itoa(totalTransactions),
		fmt.Sprintf("%.2f", totalValue),
		fmt.Sprintf("%.2f", avgOverall),
	}
	if err := writer.Write(totalRow); err != nil {
		return err
	}

	return nil
}

// writeRevenue writes revenue data
func (e *CSVExporter) writeRevenue(writer *csv.Writer, revenue dto.RevenueExport) error {
	// Section title
	if err := writer.Write([]string{"REVENUE SUMMARY"}); err != nil {
		return err
	}

	// Header row
	header := []string{"Period", "Total Revenue (Rp)", "Order Count", "Growth (%)"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Data row
	row := []string{
		revenue.Period,
		fmt.Sprintf("%.2f", revenue.TotalRevenue),
		strconv.Itoa(revenue.OrderCount),
		fmt.Sprintf("%.2f", revenue.Growth),
	}
	if err := writer.Write(row); err != nil {
		return err
	}

	return nil
}

// writeBestSellingProducts writes best selling products data
func (e *CSVExporter) writeBestSellingProducts(writer *csv.Writer, products []dto.BestSellingProductExport) error {
	// Section title
	if err := writer.Write([]string{"BEST SELLING PRODUCTS"}); err != nil {
		return err
	}

	// Header row
	header := []string{"Rank", "Product Name", "SKU", "Category", "Quantity Sold", "Revenue (Rp)", "Order Count"}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Data rows
	for i, product := range products {
		row := []string{
			strconv.Itoa(i + 1),
			product.ProductName,
			product.SKU,
			product.Category,
			strconv.Itoa(product.QuantitySold),
			fmt.Sprintf("%.2f", product.Revenue),
			strconv.Itoa(product.OrderCount),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	// Calculate totals
	var totalQuantity int
	var totalRevenue float64
	var totalOrders int
	for _, product := range products {
		totalQuantity += product.QuantitySold
		totalRevenue += product.Revenue
		totalOrders += product.OrderCount
	}

	// Write summary row
	if err := writer.Write([]string{}); err != nil {
		return err
	}
	totalRow := []string{
		"",
		"TOTAL",
		"",
		"",
		strconv.Itoa(totalQuantity),
		fmt.Sprintf("%.2f", totalRevenue),
		strconv.Itoa(totalOrders),
	}
	if err := writer.Write(totalRow); err != nil {
		return err
	}

	return nil
}
