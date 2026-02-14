package repository

import (
	"context"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"time"

	"gorm.io/gorm"
)

type DashboardAdminRepoInterface interface {
	GetDashboardSummary(ctx context.Context, startDate, endDate time.Time) (*dto.DashboardSummary, error)
	GetDailySalesSummary(ctx context.Context, date time.Time) (*dto.DailySalesSummary, error)
	GetMonthlySalesSummary(ctx context.Context, year int, month int) (*dto.MonthlySalesSummary, error)
	GetTotalRevenue(ctx context.Context, startDate, endDate time.Time) (*dto.TotalRevenue, error)
	GetBestSellingProducts(ctx context.Context, limit int, startDate, endDate time.Time) ([]dto.BestSellingProduct, error)
	GetMonthlyRevenueSummary(ctx context.Context, year int) ([]dto.MonthlyRevenue, error)
	GetOrderStatusCount(ctx context.Context, startDate, endDate time.Time) ([]dto.OrderStatusCount, error)
	GetRecentOrders(ctx context.Context, limit int) ([]entity.Order, error)
	GetNewUsersCount(ctx context.Context, startDate, endDate time.Time) (int64, error)
	GetTotalProductsCount(ctx context.Context) (int64, error)
	GetLowStockProducts(ctx context.Context, threshold int) ([]dto.LowStockProduct, error)
}

type DashboardAdminRepo struct {
	db *gorm.DB
}

func NewDashboardAdminRepo(db *gorm.DB) DashboardAdminRepoInterface {
	return &DashboardAdminRepo{db: db}
}

// GetDashboardSummary returns overall dashboard statistics
func (r *DashboardAdminRepo) GetDashboardSummary(ctx context.Context, startDate, endDate time.Time) (*dto.DashboardSummary, error) {
	var summary dto.DashboardSummary

	// Total orders in date range
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Count(&summary.TotalOrders).Error; err != nil {
		return nil, err
	}

	// Total revenue (completed orders only)
	var revenueResult struct {
		TotalRevenue float64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as total_revenue").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("payment_status = ?", "paid").
		Scan(&revenueResult).Error; err != nil {
		return nil, err
	}
	summary.TotalRevenue = revenueResult.TotalRevenue

	// Total users
	if err := r.db.WithContext(ctx).
		Model(&entity.User{}).
		Count(&summary.TotalUsers).Error; err != nil {
		return nil, err
	}

	// Total products
	if err := r.db.WithContext(ctx).
		Model(&entity.Product{}).
		Count(&summary.TotalProducts).Error; err != nil {
		return nil, err
	}

	// Order status counts
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status = ?", "pending").
		Count(&summary.PendingOrders).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status = ?", "completed").
		Count(&summary.CompletedOrders).Error; err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status = ?", "cancelled").
		Count(&summary.CancelledOrders).Error; err != nil {
		return nil, err
	}

	// Average order value
	if summary.TotalOrders > 0 {
		summary.AverageOrderValue = summary.TotalRevenue / float64(summary.TotalOrders)
	}

	// New users today
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	if err := r.db.WithContext(ctx).
		Model(&entity.User{}).
		Where("created_at BETWEEN ? AND ?", today, tomorrow).
		Count(&summary.NewUsersToday).Error; err != nil {
		return nil, err
	}

	// Low stock products (stock < 10)
	if err := r.db.WithContext(ctx).
		Model(&entity.ProductVariant{}).
		Where("stock < ?", 10).
		Where("stock > ?", 0).
		Count(&summary.LowStockProducts).Error; err != nil {
		return nil, err
	}

	return &summary, nil
}

// GetDailySalesSummary returns sales summary for a specific date
func (r *DashboardAdminRepo) GetDailySalesSummary(ctx context.Context, date time.Time) (*dto.DailySalesSummary, error) {
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	var summary dto.DailySalesSummary
	summary.Date = startOfDay

	// Total orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfDay, endOfDay).
		Count(&summary.TotalOrders).Error; err != nil {
		return nil, err
	}

	// Total revenue
	var revenueResult struct {
		TotalRevenue float64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as total_revenue").
		Where("created_at BETWEEN ? AND ?", startOfDay, endOfDay).
		Where("payment_status = ?", "paid").
		Scan(&revenueResult).Error; err != nil {
		return nil, err
	}
	summary.TotalRevenue = revenueResult.TotalRevenue

	// Completed orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfDay, endOfDay).
		Where("status = ?", "completed").
		Count(&summary.CompletedOrders).Error; err != nil {
		return nil, err
	}

	// Cancelled orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfDay, endOfDay).
		Where("status = ?", "cancelled").
		Count(&summary.CancelledOrders).Error; err != nil {
		return nil, err
	}

	// Average order value
	if summary.TotalOrders > 0 {
		summary.AverageOrderValue = summary.TotalRevenue / float64(summary.TotalOrders)
	}

	return &summary, nil
}

// GetMonthlySalesSummary returns sales summary for a specific month with daily breakdown
func (r *DashboardAdminRepo) GetMonthlySalesSummary(ctx context.Context, year int, month int) (*dto.MonthlySalesSummary, error) {
	startOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	var summary dto.MonthlySalesSummary
	summary.Year = year
	summary.Month = month

	// Total orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfMonth, endOfMonth).
		Count(&summary.TotalOrders).Error; err != nil {
		return nil, err
	}

	// Total revenue
	var revenueResult struct {
		TotalRevenue float64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as total_revenue").
		Where("created_at BETWEEN ? AND ?", startOfMonth, endOfMonth).
		Where("payment_status = ?", "paid").
		Scan(&revenueResult).Error; err != nil {
		return nil, err
	}
	summary.TotalRevenue = revenueResult.TotalRevenue

	// Completed orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfMonth, endOfMonth).
		Where("status = ?", "completed").
		Count(&summary.CompletedOrders).Error; err != nil {
		return nil, err
	}

	// Cancelled orders
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("created_at BETWEEN ? AND ?", startOfMonth, endOfMonth).
		Where("status = ?", "cancelled").
		Count(&summary.CancelledOrders).Error; err != nil {
		return nil, err
	}

	// Average order value
	if summary.TotalOrders > 0 {
		summary.AverageOrderValue = summary.TotalRevenue / float64(summary.TotalOrders)
	}

	// Daily breakdown
	var dailyData []struct {
		Day     int
		Orders  int64
		Revenue float64
	}

	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("EXTRACT(DAY FROM created_at) as day, COUNT(*) as orders, COALESCE(SUM(final_amount), 0) as revenue").
		Where("created_at BETWEEN ? AND ?", startOfMonth, endOfMonth).
		Where("payment_status = ?", "paid").
		Group("EXTRACT(DAY FROM created_at)").
		Order("day").
		Scan(&dailyData).Error; err != nil {
		return nil, err
	}

	summary.DailyBreakdown = make([]dto.DailyBreakdown, len(dailyData))
	for i, data := range dailyData {
		summary.DailyBreakdown[i] = dto.DailyBreakdown{
			Day:     data.Day,
			Orders:  data.Orders,
			Revenue: data.Revenue,
		}
	}

	return &summary, nil
}

// GetTotalRevenue returns revenue statistics
func (r *DashboardAdminRepo) GetTotalRevenue(ctx context.Context, startDate, endDate time.Time) (*dto.TotalRevenue, error) {
	var revenue dto.TotalRevenue

	// Total revenue (all paid orders)
	var totalResult struct {
		TotalRevenue float64
		TotalOrders  int64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as total_revenue, COUNT(*) as total_orders").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("payment_status = ?", "paid").
		Scan(&totalResult).Error; err != nil {
		return nil, err
	}
	revenue.TotalRevenue = totalResult.TotalRevenue
	revenue.TotalOrders = totalResult.TotalOrders

	// Completed revenue
	var completedResult struct {
		CompletedRevenue float64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as completed_revenue").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status = ?", "completed").
		Where("payment_status = ?", "paid").
		Scan(&completedResult).Error; err != nil {
		return nil, err
	}
	revenue.CompletedRevenue = completedResult.CompletedRevenue

	// Pending revenue
	var pendingResult struct {
		PendingRevenue float64
	}
	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("COALESCE(SUM(final_amount), 0) as pending_revenue").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Where("status IN ?", []string{"pending", "processing", "shipped"}).
		Where("payment_status = ?", "paid").
		Scan(&pendingResult).Error; err != nil {
		return nil, err
	}
	revenue.PendingRevenue = pendingResult.PendingRevenue

	// Average order value
	if revenue.TotalOrders > 0 {
		revenue.AverageOrderValue = revenue.TotalRevenue / float64(revenue.TotalOrders)
	}

	return &revenue, nil
}

// GetBestSellingProducts returns top selling products
func (r *DashboardAdminRepo) GetBestSellingProducts(ctx context.Context, limit int, startDate, endDate time.Time) ([]dto.BestSellingProduct, error) {
	var products []dto.BestSellingProduct

	query := `
		SELECT
			p.id as product_id,
			p.name as product_name,
			c.name as category_name,
			SUM(oi.quantity) as total_quantity,
			SUM(oi.subtotal) as total_revenue,
			COUNT(DISTINCT o.id) as order_count,
			AVG(oi.unit_price) as average_price,
			COALESCE((SELECT image_url FROM product_images WHERE product_id = p.id AND is_primary = true LIMIT 1), '') as image_url
		FROM order_items oi
		JOIN orders o ON oi.order_id = o.id
		JOIN product_variants pv ON oi.product_variant_id = pv.id
		JOIN products p ON pv.product_id = p.id
		JOIN categories c ON p.category_id = c.id
		WHERE o.created_at BETWEEN ? AND ?
		AND o.payment_status = 'paid'
		GROUP BY p.id, p.name, c.name
		ORDER BY total_quantity DESC
		LIMIT ?
	`

	if err := r.db.WithContext(ctx).Raw(query, startDate, endDate, limit).Scan(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

// GetMonthlyRevenueSummary returns revenue summary for each month in a year
func (r *DashboardAdminRepo) GetMonthlyRevenueSummary(ctx context.Context, year int) ([]dto.MonthlyRevenue, error) {
	var revenues []dto.MonthlyRevenue

	startOfYear := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endOfYear := startOfYear.AddDate(1, 0, 0)

	query := `
		SELECT
			EXTRACT(MONTH FROM created_at) as month,
			EXTRACT(YEAR FROM created_at) as year,
			COALESCE(SUM(final_amount), 0) as revenue,
			COUNT(*) as orders
		FROM orders
		WHERE created_at BETWEEN ? AND ?
		AND payment_status = 'paid'
		GROUP BY EXTRACT(YEAR FROM created_at), EXTRACT(MONTH FROM created_at)
		ORDER BY month
	`

	if err := r.db.WithContext(ctx).Raw(query, startOfYear, endOfYear).Scan(&revenues).Error; err != nil {
		return nil, err
	}

	return revenues, nil
}

// GetOrderStatusCount returns count of orders by status
func (r *DashboardAdminRepo) GetOrderStatusCount(ctx context.Context, startDate, endDate time.Time) ([]dto.OrderStatusCount, error) {
	var statusCounts []dto.OrderStatusCount

	if err := r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Select("status, COUNT(*) as count").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Group("status").
		Scan(&statusCounts).Error; err != nil {
		return nil, err
	}

	return statusCounts, nil
}

// GetRecentOrders returns recent orders
func (r *DashboardAdminRepo) GetRecentOrders(ctx context.Context, limit int) ([]entity.Order, error) {
	var orders []entity.Order

	if err := r.db.WithContext(ctx).
		Preload("User").
		Preload("Items").
		Order("created_at DESC").
		Limit(limit).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

// GetNewUsersCount returns count of new users in date range
func (r *DashboardAdminRepo) GetNewUsersCount(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	var count int64

	if err := r.db.WithContext(ctx).
		Model(&entity.User{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// GetTotalProductsCount returns total number of products
func (r *DashboardAdminRepo) GetTotalProductsCount(ctx context.Context) (int64, error) {
	var count int64

	if err := r.db.WithContext(ctx).
		Model(&entity.Product{}).
		Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

// GetLowStockProducts returns products with low stock
func (r *DashboardAdminRepo) GetLowStockProducts(ctx context.Context, threshold int) ([]dto.LowStockProduct, error) {
	var products []dto.LowStockProduct

	query := `
		SELECT
			p.id as product_id,
			p.name as product_name,
			pv.id as variant_id,
			pv.variant_name as variant_name,
			pv.sku as sku,
			pv.stock as stock,
			p.total_sold as total_sold,
			c.name as category_name
		FROM product_variants pv
		JOIN products p ON pv.product_id = p.id
		JOIN categories c ON p.category_id = c.id
		WHERE pv.stock <= ? AND pv.stock > 0
		ORDER BY pv.stock ASC
	`

	if err := r.db.WithContext(ctx).Raw(query, threshold).Scan(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}
