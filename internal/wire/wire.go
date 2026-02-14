package wire

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/adaptor"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/middleware"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

// Wiring initializes all routes with dependency injection
func Wiring(repo repository.Repository, cfg *utils.Config, db *gorm.DB) *gin.Engine {
	utils.Info("Starting route wiring process")

	// Set Gin mode based on environment
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
		utils.Info("Gin mode set to release")
	} else {
		utils.Info("Gin mode set to debug")
	}

	router := gin.New()

	// Global middlewares
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg))

	// Initialize all use cases
	utils.Info("Initializing use cases")
	usecases := usecase.NewUseCase(repo, cfg, db)

	// Initialize all adaptors
	utils.Info("Initializing adaptors")
	adaptors := adaptor.NewAdaptor(usecases)

	// Health check with adaptors
	wireHealth(router)

	// repo
	authRepo := repository.NewAuthRepository(repo)

	// API v1 routes
	utils.Info("Wiring API v1 endpoints")
	apiV1 := router.Group("/api/v1")
	wireStaff(apiV1, adaptors)
	wireAuth(apiV1, repo, cfg, authRepo)
	wireCategory(apiV1, adaptors, cfg, authRepo)
	wireBanner(apiV1, repo, cfg, authRepo)
	wireDashboardAdmin(apiV1, adaptors, cfg, authRepo)

	utils.Info("Route wiring completed successfully")
	return router
}

// wireHealth wires health check endpoints using Adaptor struct
func wireHealth(router *gin.Engine) {
	handler := adaptor.NewHealthHandler()
	router.GET("/health", handler.HealthCheck)
	router.GET("/ping", handler.Ping)
}

func wireAuth(router *gin.RouterGroup, repo repository.Repository, cfg *utils.Config, _ *repository.AuthRepository) { // unused typeshit repo
	authUseCase := usecase.NewAuthUseCase(repo, cfg)
	authHandler := adaptor.NewAuthHandler(authUseCase, cfg)

	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/forgot-password", authHandler.ForgotPassword)
		auth.POST("/reset-password", authHandler.ResetPassword)
		auth.POST("/check-email", authHandler.CheckEmail)
	}
}

// wireStaff wires staff management endpoints
func wireStaff(router *gin.RouterGroup, adaptors adaptor.Adaptor) {
	staff := router.Group("/staff")
	{
		// Public routes (require authentication but not admin)
		staff.GET("", adaptors.Staff.GetAllStaff)
		staff.GET("/:id", adaptors.Staff.GetStaffDetail)

		// Admin only routes
		staff.POST("", adaptors.Staff.CreateStaff)       // TODO: Add admin middleware
		staff.PUT("/:id", adaptors.Staff.UpdateStaff)    // TODO: Add admin middleware
		staff.DELETE("/:id", adaptors.Staff.DeleteStaff) // TODO: Add admin middleware
	}

	utils.Info("Staff endpoints wired successfully",
		zap.Int("total_routes", 5),
		zap.String("base_path", "/api/v1/staff"))
}

// wireCategory wires category management endpoints
func wireCategory(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	category := router.Group("/category")
	{
		// public routes
		category.GET("", adaptors.Category.GetAllCategory)

		// admin only
		// category.POST("", adaptors.Category.CreateCategory)       // TODO: Add admin middleware
		// category.PUT("/:id", adaptors.Category.UpdateCategory)    // TODO: Add admin middleware
		// category.DELETE("/:id", adaptors.Category.DeleteCategory) // TODO: Add admin middleware

		category.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM"))
		{
			category.POST("", adaptors.Category.CreateCategory)
			category.PUT("/:id", adaptors.Category.UpdateCategory)
			category.DELETE("/:id", adaptors.Category.DeleteCategory)
		}
	}

	utils.Info("Category endpoint wired successfully",
		zap.Int("total_routes", 4),
		zap.String("base_path", "/api/v1/category"))
}

func wireBanner(router *gin.RouterGroup, repo repository.Repository, cfg *utils.Config, authRepo *repository.AuthRepository) {
	uploadService, err := utils.NewUploadService(cfg)
	if err != nil {
		utils.Warn("CDN upload service not available", zap.Error(err))
	}

	bannerUseCase := usecase.NewBannerUseCase(repo)
	bannerHandler := adaptor.NewBannerHandler(bannerUseCase, uploadService)

	banners := router.Group("/banners")
	{
		banners.GET("/active", bannerHandler.GetActiveBanners)
		banners.GET("", bannerHandler.GetAll)
		banners.GET("/:id", bannerHandler.GetByID)

		adminBanners := banners.Group("")
		adminBanners.Use(middleware.Auth(cfg, authRepo))
		adminBanners.Use(middleware.RequireRole("ADM"))
		{
			adminBanners.POST("", bannerHandler.Create)
			adminBanners.PUT("/:id", bannerHandler.Update)
			adminBanners.DELETE("/:id", bannerHandler.Delete)
		}
	}
}

// wireDashboardAdmin wires dashboard admin endpoints
func wireDashboardAdmin(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	dashboard := router.Group("/admin/dashboard")
	dashboard.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM"))
	{
		dashboard.GET("/summary", adaptors.DashboardAdmin.GetDashboardSummary)
		dashboard.GET("/daily-sales", adaptors.DashboardAdmin.GetDailySalesSummary)
		dashboard.GET("/monthly-sales", adaptors.DashboardAdmin.GetMonthlySalesSummary)
		dashboard.GET("/revenue", adaptors.DashboardAdmin.GetTotalRevenue)
		dashboard.GET("/best-selling", adaptors.DashboardAdmin.GetBestSellingProducts)
		dashboard.GET("/monthly-revenue", adaptors.DashboardAdmin.GetMonthlyRevenueSummary)
		dashboard.GET("/order-status", adaptors.DashboardAdmin.GetOrderStatusCount)
		dashboard.GET("/recent-orders", adaptors.DashboardAdmin.GetRecentOrders)
		dashboard.GET("/low-stock", adaptors.DashboardAdmin.GetLowStockProducts)
	}

	utils.Info("Dashboard admin endpoints wired successfully",
		zap.Int("total_routes", 9),
		zap.String("base_path", "/api/v1/admin/dashboard"))
}

// notImplemented is a temporary handler for routes not yet implemented
func notImplemented(feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.ErrorResponse(c, http.StatusNotImplemented, "Not implemented yet", gin.H{
			"feature": feature,
		})
	}
}
