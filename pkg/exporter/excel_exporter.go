package exporter

import (
	"fmt"
	"io"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"

	"github.com/xuri/excelize/v2"
)

// ExcelExporter handles Excel export operations
type ExcelExporter struct{}

// NewExcelExporter creates a new instance of ExcelExporter
func NewExcelExporter() *ExcelExporter {
	return &ExcelExporter{}
}

// ExportDashboardData exports dashboard data to Excel format
func (e *ExcelExporter) ExportDashboardData(writer io.Writer, data *dto.DashboardExportData) error {
	// Create a new Excel file
	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("Error closing excel file: %v\n", err)
		}
	}()

	// Create sheets
	salesSheetName := "Ringkasan Penjualan"
	productsSheetName := "Produk Terlaris"
	revenueSheetName := "Pendapatan"

	// Rename default sheet
	defaultSheet := f.GetSheetName(0)
	if err := f.SetSheetName(defaultSheet, salesSheetName); err != nil {
		return fmt.Errorf("failed to rename default sheet: %w", err)
	}

	// Create additional sheets
	if _, err := f.NewSheet(productsSheetName); err != nil {
		return fmt.Errorf("failed to create products sheet: %w", err)
	}

	if _, err := f.NewSheet(revenueSheetName); err != nil {
		return fmt.Errorf("failed to create revenue sheet: %w", err)
	}

	// Write metadata
	if err := e.writeMetadata(f, salesSheetName, data); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	// Write Sales Summary
	if err := e.writeSalesSummary(f, salesSheetName, data.SalesSummary, data); err != nil {
		return fmt.Errorf("failed to write sales summary: %w", err)
	}

	// Write Revenue
	if err := e.writeRevenue(f, revenueSheetName, data.Revenue, data); err != nil {
		return fmt.Errorf("failed to write revenue: %w", err)
	}

	// Write Best Selling Products
	if err := e.writeBestSellingProducts(f, productsSheetName, data.BestSellingProducts, data); err != nil {
		return fmt.Errorf("failed to write best selling products: %w", err)
	}

	// Set active sheet
	f.SetActiveSheet(0)

	// Write to writer
	if err := f.Write(writer); err != nil {
		return fmt.Errorf("failed to write excel file: %w", err)
	}

	return nil
}

// writeMetadata writes export metadata to the sheet
func (e *ExcelExporter) writeMetadata(f *excelize.File, sheetName string, data *dto.DashboardExportData) error {
	// Create header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   14,
			Color:  "FFFFFF",
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	// Set title
	if err := f.SetCellValue(sheetName, "A1", "Dashboard Export Report"); err != nil {
		return err
	}
	if err := f.MergeCell(sheetName, "A1", "D1"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, "A1", "D1", headerStyle); err != nil {
		return err
	}
	if err := f.SetRowHeight(sheetName, 1, 25); err != nil {
		return err
	}

	// Create info style
	infoStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   10,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"E7E6E6"},
			Pattern: 1,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create info style: %w", err)
	}

	// Set exported date
	if err := f.SetCellValue(sheetName, "A2", "Exported At:"); err != nil {
		return err
	}
	if err := f.SetCellValue(sheetName, "B2", data.ExportedAt.Format("2006-01-02 15:04:05")); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, "A2", "A2", infoStyle); err != nil {
		return err
	}

	// Set period
	if err := f.SetCellValue(sheetName, "A3", "Period:"); err != nil {
		return err
	}
	period := fmt.Sprintf("%s to %s", data.StartDate.Format("2006-01-02"), data.EndDate.Format("2006-01-02"))
	if err := f.SetCellValue(sheetName, "B3", period); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, "A3", "A3", infoStyle); err != nil {
		return err
	}

	return nil
}

// writeSalesSummary writes sales summary data to the sheet
func (e *ExcelExporter) writeSalesSummary(f *excelize.File, sheetName string, summaries []dto.SalesSummaryExport, data *dto.DashboardExportData) error {
	startRow := 5

	// Create header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Color:  "FFFFFF",
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"2E75B6"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	// Write headers
	headers := []string{"Tanggal", "Jumlah Transaksi", "Total Nilai (Rp)", "Rata-rata Order (Rp)"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+i, startRow)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cell, cell, headerStyle); err != nil {
			return err
		}
	}

	// Create data style
	dataStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create data style: %w", err)
	}

	// Create number style
	numberStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt: 4, // Number format with thousand separator
	})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}

	// Create currency style
	currencyStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       164, // Custom number format
		CustomNumFmt: stringPtr("#,##0.00"),
	})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}

	// Write data rows
	var totalTransactions int
	var totalValue float64

	for i, summary := range summaries {
		row := startRow + 1 + i

		// Date
		cellA := fmt.Sprintf("A%d", row)
		if err := f.SetCellValue(sheetName, cellA, summary.Date); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellA, cellA, dataStyle); err != nil {
			return err
		}

		// Transaction Count
		cellB := fmt.Sprintf("B%d", row)
		if err := f.SetCellValue(sheetName, cellB, summary.TransactionCount); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellB, cellB, numberStyle); err != nil {
			return err
		}

		// Total Value
		cellC := fmt.Sprintf("C%d", row)
		if err := f.SetCellValue(sheetName, cellC, summary.TotalValue); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellC, cellC, currencyStyle); err != nil {
			return err
		}

		// Average Order Value
		cellD := fmt.Sprintf("D%d", row)
		if err := f.SetCellValue(sheetName, cellD, summary.AverageOrderValue); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellD, cellD, currencyStyle); err != nil {
			return err
		}

		totalTransactions += summary.TransactionCount
		totalValue += summary.TotalValue
	}

	// Write total row
	totalRow := startRow + 1 + len(summaries)
	totalStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFD966"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create total style: %w", err)
	}

	totalCurrencyStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFD966"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       164,
		CustomNumFmt: stringPtr("#,##0.00"),
	})
	if err != nil {
		return fmt.Errorf("failed to create total currency style: %w", err)
	}

	avgOverall := float64(0)
	if totalTransactions > 0 {
		avgOverall = totalValue / float64(totalTransactions)
	}

	cellA := fmt.Sprintf("A%d", totalRow)
	if err := f.SetCellValue(sheetName, cellA, "TOTAL"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellA, cellA, totalStyle); err != nil {
		return err
	}

	cellB := fmt.Sprintf("B%d", totalRow)
	if err := f.SetCellValue(sheetName, cellB, totalTransactions); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellB, cellB, totalStyle); err != nil {
		return err
	}

	cellC := fmt.Sprintf("C%d", totalRow)
	if err := f.SetCellValue(sheetName, cellC, totalValue); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellC, cellC, totalCurrencyStyle); err != nil {
		return err
	}

	cellD := fmt.Sprintf("D%d", totalRow)
	if err := f.SetCellValue(sheetName, cellD, avgOverall); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellD, cellD, totalCurrencyStyle); err != nil {
		return err
	}

	// Set column widths
	if err := f.SetColWidth(sheetName, "A", "A", 15); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "B", "B", 20); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "C", "D", 25); err != nil {
		return err
	}

	return nil
}

// writeRevenue writes revenue data to the sheet
func (e *ExcelExporter) writeRevenue(f *excelize.File, sheetName string, revenue dto.RevenueExport, data *dto.DashboardExportData) error {
	// Write metadata first
	if err := e.writeMetadata(f, sheetName, data); err != nil {
		return err
	}

	startRow := 5

	// Create header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Color:  "FFFFFF",
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"2E75B6"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	// Write headers
	headers := []string{"Periode", "Total Pendapatan (Rp)", "Jumlah Order", "Pertumbuhan (%)"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+i, startRow)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cell, cell, headerStyle); err != nil {
			return err
		}
	}

	// Create data styles
	dataStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create data style: %w", err)
	}

	currencyStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       164,
		CustomNumFmt: stringPtr("#,##0.00"),
	})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}

	numberStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt: 4,
	})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}

	percentStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt: 10, // Percentage format
	})
	if err != nil {
		return fmt.Errorf("failed to create percent style: %w", err)
	}

	// Write data
	row := startRow + 1

	cellA := fmt.Sprintf("A%d", row)
	if err := f.SetCellValue(sheetName, cellA, revenue.Period); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellA, cellA, dataStyle); err != nil {
		return err
	}

	cellB := fmt.Sprintf("B%d", row)
	if err := f.SetCellValue(sheetName, cellB, revenue.TotalRevenue); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellB, cellB, currencyStyle); err != nil {
		return err
	}

	cellC := fmt.Sprintf("C%d", row)
	if err := f.SetCellValue(sheetName, cellC, revenue.OrderCount); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellC, cellC, numberStyle); err != nil {
		return err
	}

	cellD := fmt.Sprintf("D%d", row)
	if err := f.SetCellValue(sheetName, cellD, revenue.Growth/100); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellD, cellD, percentStyle); err != nil {
		return err
	}

	// Set column widths
	if err := f.SetColWidth(sheetName, "A", "A", 30); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "B", "B", 25); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "C", "C", 18); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "D", "D", 20); err != nil {
		return err
	}

	return nil
}

// writeBestSellingProducts writes best selling products data to the sheet
func (e *ExcelExporter) writeBestSellingProducts(f *excelize.File, sheetName string, products []dto.BestSellingProductExport, data *dto.DashboardExportData) error {
	// Write metadata first
	if err := e.writeMetadata(f, sheetName, data); err != nil {
		return err
	}

	startRow := 5

	// Create header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Color:  "FFFFFF",
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"2E75B6"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	// Write headers
	headers := []string{"Rank", "Nama Produk", "SKU", "Kategori", "Jumlah Terjual", "Pendapatan (Rp)", "Jumlah Order"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+i, startRow)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cell, cell, headerStyle); err != nil {
			return err
		}
	}

	// Create data styles
	dataStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create data style: %w", err)
	}

	numberStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt: 4,
	})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}

	currencyStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       164,
		CustomNumFmt: stringPtr("#,##0.00"),
	})
	if err != nil {
		return fmt.Errorf("failed to create currency style: %w", err)
	}

	rankStyle, err := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Font: &excelize.Font{
			Bold: true,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create rank style: %w", err)
	}

	// Write data rows
	var totalQuantity int
	var totalRevenue float64
	var totalOrders int

	for i, product := range products {
		row := startRow + 1 + i

		// Rank
		cellA := fmt.Sprintf("A%d", row)
		if err := f.SetCellValue(sheetName, cellA, i+1); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellA, cellA, rankStyle); err != nil {
			return err
		}

		// Product Name
		cellB := fmt.Sprintf("B%d", row)
		if err := f.SetCellValue(sheetName, cellB, product.ProductName); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellB, cellB, dataStyle); err != nil {
			return err
		}

		// SKU
		cellC := fmt.Sprintf("C%d", row)
		if err := f.SetCellValue(sheetName, cellC, product.SKU); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellC, cellC, dataStyle); err != nil {
			return err
		}

		// Category
		cellD := fmt.Sprintf("D%d", row)
		if err := f.SetCellValue(sheetName, cellD, product.Category); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellD, cellD, dataStyle); err != nil {
			return err
		}

		// Quantity Sold
		cellE := fmt.Sprintf("E%d", row)
		if err := f.SetCellValue(sheetName, cellE, product.QuantitySold); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellE, cellE, numberStyle); err != nil {
			return err
		}

		// Revenue
		cellF := fmt.Sprintf("F%d", row)
		if err := f.SetCellValue(sheetName, cellF, product.Revenue); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellF, cellF, currencyStyle); err != nil {
			return err
		}

		// Order Count
		cellG := fmt.Sprintf("G%d", row)
		if err := f.SetCellValue(sheetName, cellG, product.OrderCount); err != nil {
			return err
		}
		if err := f.SetCellStyle(sheetName, cellG, cellG, numberStyle); err != nil {
			return err
		}

		totalQuantity += product.QuantitySold
		totalRevenue += product.Revenue
		totalOrders += product.OrderCount
	}

	// Write total row
	totalRow := startRow + 1 + len(products)
	totalStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFD966"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create total style: %w", err)
	}

	totalCurrencyStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:   true,
			Size:   11,
			Family: "Calibri",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"FFD966"},
			Pattern: 1,
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 2},
			{Type: "top", Color: "000000", Style: 2},
			{Type: "right", Color: "000000", Style: 2},
			{Type: "bottom", Color: "000000", Style: 2},
		},
		Alignment: &excelize.Alignment{
			Horizontal: "right",
			Vertical:   "center",
		},
		NumFmt:       164,
		CustomNumFmt: stringPtr("#,##0.00"),
	})
	if err != nil {
		return fmt.Errorf("failed to create total currency style: %w", err)
	}

	// Empty cells with style
	cellA := fmt.Sprintf("A%d", totalRow)
	if err := f.SetCellValue(sheetName, cellA, ""); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellA, cellA, totalStyle); err != nil {
		return err
	}

	cellB := fmt.Sprintf("B%d", totalRow)
	if err := f.SetCellValue(sheetName, cellB, "TOTAL"); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellB, cellB, totalStyle); err != nil {
		return err
	}

	cellC := fmt.Sprintf("C%d", totalRow)
	if err := f.SetCellValue(sheetName, cellC, ""); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellC, cellC, totalStyle); err != nil {
		return err
	}

	cellD := fmt.Sprintf("D%d", totalRow)
	if err := f.SetCellValue(sheetName, cellD, ""); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellD, cellD, totalStyle); err != nil {
		return err
	}

	cellE := fmt.Sprintf("E%d", totalRow)
	if err := f.SetCellValue(sheetName, cellE, totalQuantity); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellE, cellE, totalStyle); err != nil {
		return err
	}

	cellF := fmt.Sprintf("F%d", totalRow)
	if err := f.SetCellValue(sheetName, cellF, totalRevenue); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellF, cellF, totalCurrencyStyle); err != nil {
		return err
	}

	cellG := fmt.Sprintf("G%d", totalRow)
	if err := f.SetCellValue(sheetName, cellG, totalOrders); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheetName, cellG, cellG, totalStyle); err != nil {
		return err
	}

	// Set column widths
	if err := f.SetColWidth(sheetName, "A", "A", 8); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "B", "B", 35); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "C", "C", 18); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "D", "D", 18); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "E", "E", 18); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "F", "F", 22); err != nil {
		return err
	}
	if err := f.SetColWidth(sheetName, "G", "G", 18); err != nil {
		return err
	}

	return nil
}

// stringPtr returns a pointer to the given string
func stringPtr(s string) *string {
	return &s
}
