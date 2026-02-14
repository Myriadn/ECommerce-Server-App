package adaptor

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/exporter"

	"github.com/gin-gonic/gin"
)

type DashboardAdminHandler struct {
	dashboardUseCase usecase.DashboardAdminUseCaseInterface
	exportService    *usecase.DashboardExportService
	csvExporter      *exporter.CSVExporter
	excelExporter    *exporter.ExcelExporter
}

func NewDashboardAdminHandler(dashboardUseCase usecase.DashboardAdminUseCaseInterface) *DashboardAdminHandler {
	return &DashboardAdminHandler{
		dashboardUseCase: dashboardUseCase,
		exportService:    usecase.NewDashboardExportService(),
		csvExporter:      exporter.NewCSVExporter(),
		excelExporter:    exporter.NewExcelExporter(),
	}
}

// GetDashboardSummary godoc
// @Summary Get dashboard summary
// @Description Get overall dashboard statistics for admin
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/summary [get]
func (h *DashboardAdminHandler) GetDashboardSummary(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Default to last 30 days if not specified
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid start_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		startDate = parsed
	}

	if endDateStr != "" {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid end_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		endDate = parsed
	}

	summary, err := h.dashboardUseCase.GetDashboardSummary(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get dashboard summary",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}

// GetDailySalesSummary godoc
// @Summary Get daily sales summary
// @Description Get sales summary for a specific date
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param date query string true "Date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/daily-sales [get]
func (h *DashboardAdminHandler) GetDailySalesSummary(c *gin.Context) {
	dateStr := c.Query("date")
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02")
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid date format",
			"message": "Please use YYYY-MM-DD format",
		})
		return
	}

	summary, err := h.dashboardUseCase.GetDailySalesSummary(c.Request.Context(), date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get daily sales summary",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}

// GetMonthlySalesSummary godoc
// @Summary Get monthly sales summary
// @Description Get sales summary for a specific month with daily breakdown
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param year query int true "Year"
// @Param month query int true "Month (1-12)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/monthly-sales [get]
func (h *DashboardAdminHandler) GetMonthlySalesSummary(c *gin.Context) {
	yearStr := c.Query("year")
	monthStr := c.Query("month")

	// Default to current month if not specified
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	if yearStr != "" {
		parsed, err := strconv.Atoi(yearStr)
		if err != nil || parsed < 2000 || parsed > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid year",
				"message": "Year must be between 2000 and 2100",
			})
			return
		}
		year = parsed
	}

	if monthStr != "" {
		parsed, err := strconv.Atoi(monthStr)
		if err != nil || parsed < 1 || parsed > 12 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid month",
				"message": "Month must be between 1 and 12",
			})
			return
		}
		month = parsed
	}

	summary, err := h.dashboardUseCase.GetMonthlySalesSummary(c.Request.Context(), year, month)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get monthly sales summary",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    summary,
	})
}

// GetTotalRevenue godoc
// @Summary Get total revenue
// @Description Get revenue statistics for a date range
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/revenue [get]
func (h *DashboardAdminHandler) GetTotalRevenue(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Default to last 30 days if not specified
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid start_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		startDate = parsed
	}

	if endDateStr != "" {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid end_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		endDate = parsed
	}

	revenue, err := h.dashboardUseCase.GetTotalRevenue(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get revenue data",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    revenue,
	})
}

// GetBestSellingProducts godoc
// @Summary Get best selling products
// @Description Get top selling products with statistics
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param limit query int false "Limit (default 10)"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/best-selling [get]
func (h *DashboardAdminHandler) GetBestSellingProducts(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid limit",
			"message": "Limit must be between 1 and 100",
		})
		return
	}

	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Default to last 30 days if not specified
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid start_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		startDate = parsed
	}

	if endDateStr != "" {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid end_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		endDate = parsed
	}

	products, err := h.dashboardUseCase.GetBestSellingProducts(c.Request.Context(), limit, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get best selling products",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    products,
	})
}

// GetMonthlyRevenueSummary godoc
// @Summary Get monthly revenue summary
// @Description Get revenue summary for each month in a year
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param year query int false "Year (default current year)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/monthly-revenue [get]
func (h *DashboardAdminHandler) GetMonthlyRevenueSummary(c *gin.Context) {
	yearStr := c.Query("year")
	year := time.Now().Year()

	if yearStr != "" {
		parsed, err := strconv.Atoi(yearStr)
		if err != nil || parsed < 2000 || parsed > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid year",
				"message": "Year must be between 2000 and 2100",
			})
			return
		}
		year = parsed
	}

	revenues, err := h.dashboardUseCase.GetMonthlyRevenueSummary(c.Request.Context(), year)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get monthly revenue summary",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    revenues,
	})
}

// GetOrderStatusCount godoc
// @Summary Get order status count
// @Description Get count of orders by status
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/order-status [get]
func (h *DashboardAdminHandler) GetOrderStatusCount(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Default to last 30 days if not specified
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid start_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		startDate = parsed
	}

	if endDateStr != "" {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid end_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		endDate = parsed
	}

	statusCounts, err := h.dashboardUseCase.GetOrderStatusCount(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get order status count",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    statusCounts,
	})
}

// GetRecentOrders godoc
// @Summary Get recent orders
// @Description Get list of recent orders
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param limit query int false "Limit (default 10)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/recent-orders [get]
func (h *DashboardAdminHandler) GetRecentOrders(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid limit",
			"message": "Limit must be between 1 and 100",
		})
		return
	}

	orders, err := h.dashboardUseCase.GetRecentOrders(c.Request.Context(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get recent orders",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    orders,
	})
}

// GetLowStockProducts godoc
// @Summary Get low stock products
// @Description Get products with low stock levels
// @Tags Admin Dashboard
// @Accept json
// @Produce json
// @Param threshold query int false "Stock threshold (default 10)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/low-stock [get]
func (h *DashboardAdminHandler) GetLowStockProducts(c *gin.Context) {
	thresholdStr := c.DefaultQuery("threshold", "10")
	threshold, err := strconv.Atoi(thresholdStr)
	if err != nil || threshold < 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid threshold",
			"message": "Threshold must be a positive number",
		})
		return
	}

	products, err := h.dashboardUseCase.GetLowStockProducts(c.Request.Context(), threshold)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get low stock products",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    products,
	})
}

// ExportDashboardData godoc
// @Summary Export dashboard data
// @Description Export dashboard data to CSV or Excel format
// @Tags Admin Dashboard
// @Accept json
// @Produce application/octet-stream
// @Param format query string true "Export format (csv or excel)"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {file} file
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /admin/dashboard/export [get]
func (h *DashboardAdminHandler) ExportDashboardData(c *gin.Context) {
	// Get format parameter
	format := c.Query("format")
	if format == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Missing format parameter",
			"message": "Please specify format as 'csv' or 'excel'",
		})
		return
	}

	// Validate format
	if format != "csv" && format != "excel" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid format",
			"message": "Format must be 'csv' or 'excel'",
		})
		return
	}

	// Parse date range
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Default to last 30 days if not specified
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		parsed, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid start_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		startDate = parsed
	}

	if endDateStr != "" {
		parsed, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid end_date format",
				"message": "Please use YYYY-MM-DD format",
			})
			return
		}
		endDate = parsed
	}

	// Validate date range
	if startDate.After(endDate) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid date range",
			"message": "Start date must be before end date",
		})
		return
	}

	// Get export data
	data, err := h.exportService.GetExportData(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get export data",
			"message": err.Error(),
		})
		return
	}

	// Generate filename
	timestamp := time.Now().Format("20060102_150405")
	var filename string
	var contentType string

	switch format {
	case "csv":
		filename = fmt.Sprintf("dashboard_export_%s.csv", timestamp)
		contentType = "text/csv"

		// Set headers for CSV
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Transfer-Encoding", "binary")

		// Export to CSV
		if err := h.csvExporter.ExportDashboardData(c.Writer, data); err != nil {
			// Cannot send JSON error after headers are set, log it instead
			c.Status(http.StatusInternalServerError)
			return
		}

	case "excel":
		filename = fmt.Sprintf("dashboard_export_%s.xlsx", timestamp)
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

		// Set headers for Excel
		c.Header("Content-Type", contentType)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Transfer-Encoding", "binary")

		// Export to Excel
		if err := h.excelExporter.ExportDashboardData(c.Writer, data); err != nil {
			// Cannot send JSON error after headers are set, log it instead
			c.Status(http.StatusInternalServerError)
			return
		}
	}
}
