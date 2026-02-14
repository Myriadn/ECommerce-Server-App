package usecase

import (
	"context"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"time"
)

type DashboardAdminUseCaseInterface interface {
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

type DashboardAdminUseCase struct {
	dashboardRepo repository.DashboardAdminRepoInterface
}

func NewDashboardAdminUseCase(dashboardRepo repository.DashboardAdminRepoInterface) DashboardAdminUseCaseInterface {
	return &DashboardAdminUseCase{
		dashboardRepo: dashboardRepo,
	}
}

// GetDashboardSummary returns overall dashboard statistics
func (u *DashboardAdminUseCase) GetDashboardSummary(ctx context.Context, startDate, endDate time.Time) (*dto.DashboardSummary, error) {
	return u.dashboardRepo.GetDashboardSummary(ctx, startDate, endDate)
}

// GetDailySalesSummary returns sales summary for a specific date
func (u *DashboardAdminUseCase) GetDailySalesSummary(ctx context.Context, date time.Time) (*dto.DailySalesSummary, error) {
	return u.dashboardRepo.GetDailySalesSummary(ctx, date)
}

// GetMonthlySalesSummary returns sales summary for a specific month with daily breakdown
func (u *DashboardAdminUseCase) GetMonthlySalesSummary(ctx context.Context, year int, month int) (*dto.MonthlySalesSummary, error) {
	return u.dashboardRepo.GetMonthlySalesSummary(ctx, year, month)
}

// GetTotalRevenue returns revenue statistics
func (u *DashboardAdminUseCase) GetTotalRevenue(ctx context.Context, startDate, endDate time.Time) (*dto.TotalRevenue, error) {
	return u.dashboardRepo.GetTotalRevenue(ctx, startDate, endDate)
}

// GetBestSellingProducts returns top selling products
func (u *DashboardAdminUseCase) GetBestSellingProducts(ctx context.Context, limit int, startDate, endDate time.Time) ([]dto.BestSellingProduct, error) {
	return u.dashboardRepo.GetBestSellingProducts(ctx, limit, startDate, endDate)
}

// GetMonthlyRevenueSummary returns revenue summary for each month in a year
func (u *DashboardAdminUseCase) GetMonthlyRevenueSummary(ctx context.Context, year int) ([]dto.MonthlyRevenue, error) {
	return u.dashboardRepo.GetMonthlyRevenueSummary(ctx, year)
}

// GetOrderStatusCount returns count of orders by status
func (u *DashboardAdminUseCase) GetOrderStatusCount(ctx context.Context, startDate, endDate time.Time) ([]dto.OrderStatusCount, error) {
	return u.dashboardRepo.GetOrderStatusCount(ctx, startDate, endDate)
}

// GetRecentOrders returns recent orders
func (u *DashboardAdminUseCase) GetRecentOrders(ctx context.Context, limit int) ([]entity.Order, error) {
	return u.dashboardRepo.GetRecentOrders(ctx, limit)
}

// GetNewUsersCount returns count of new users in date range
func (u *DashboardAdminUseCase) GetNewUsersCount(ctx context.Context, startDate, endDate time.Time) (int64, error) {
	return u.dashboardRepo.GetNewUsersCount(ctx, startDate, endDate)
}

// GetTotalProductsCount returns total number of products
func (u *DashboardAdminUseCase) GetTotalProductsCount(ctx context.Context) (int64, error) {
	return u.dashboardRepo.GetTotalProductsCount(ctx)
}

// GetLowStockProducts returns products with low stock
func (u *DashboardAdminUseCase) GetLowStockProducts(ctx context.Context, threshold int) ([]dto.LowStockProduct, error) {
	return u.dashboardRepo.GetLowStockProducts(ctx, threshold)
}
