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
	wireProduct(apiV1, adaptors, cfg, authRepo)
	wireProductVariant(apiV1, adaptors, cfg, authRepo)
	wireProductImage(apiV1, adaptors, cfg, authRepo)
	wireCart(apiV1, adaptors, cfg, authRepo)
	wireBanner(apiV1, repo, cfg, authRepo)
	wirePromotion(apiV1, adaptors, cfg, authRepo)
	wireDashboardAdmin(apiV1, adaptors, cfg, authRepo)
	wireOrder(apiV1, adaptors, cfg, authRepo)
	wireCustomer(apiV1, adaptors, cfg, authRepo)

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

		// admin and staff only
		category.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM", "STF"))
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

// wireProduct wires product management endpoints
func wireProduct(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	product := router.Group("/product")
	{
		// public routes
		product.GET("", adaptors.Product.GetAllProduct)
		product.GET("/:id", adaptors.Product.GetProductByID)

		// admin and staff only
		product.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM", "STF"))
		{
			product.POST("", adaptors.Product.CreateProduct)
			product.PUT("/:id", adaptors.Product.UpdateProduct)
		}

		// admin only
		product.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM"))
		{
			product.DELETE("/:id", adaptors.Product.DeleteProduct)
		}

	}

	utils.Info("Product endpoint wired successfully",
		zap.Int("total_routes", 5),
		zap.String("base_path", "/api/v1/product"))
}

// wireProduct wires product variant management endpoints
func wireProductVariant(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	product := router.Group("/product/:id/variant")

	// public routes
	product.GET("", adaptors.ProductVariant.GetAllProductVariant)

	// admin and staff only
	product.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM", "STF"))
	{
		product.POST("", adaptors.ProductVariant.CreateProductVariant)
		product.DELETE("/:productVariantId", adaptors.ProductVariant.DeleteProductVariant)
	}

	utils.Info("Product variant endpoint wired successfully",
		zap.Int("total_routes", 3),
		zap.String("base_path", "/api/v1/product/:id/variant"))
}

// wireProduct wires product image management endpoints
func wireProductImage(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	product := router.Group("/product/:id/image")

	// public routes
	product.GET("", adaptors.ProductImage.GetAllProductImage)
	
	// admin and staff only
	product.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM", "STF"))
	{
		product.POST("", adaptors.ProductImage.CreateProductImage)
		product.DELETE("/:productImageId", adaptors.ProductImage.DeleteProductImage)
	}

	utils.Info("Product image endpoint wired successfully",
		zap.Int("total_routes", 3),
		zap.String("base_path", "/api/v1/product/:id/image"))
}

// wireCart wires cart management endpoints
func wireCart(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	cart := router.Group("/cart/:userId")
	{
		// customer only with id customer
		cart.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("CUST"))
		{
			cart.GET("", adaptors.Cart.GetAllCart)
			cart.POST("", adaptors.Cart.CreateCart)
			cart.PUT("/:id", adaptors.Cart.UpdateCart)
			cart.DELETE("/:id", adaptors.Cart.DeleteCart)
		}
	}

	utils.Info("Product endpoint wired successfully",
		zap.Int("total_routes", 4),
		zap.String("base_path", "/api/v1/cart/:userId"))
}

// wireOrder wires order management endpoints
func wireOrder(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	order := router.Group("/order")
	{
		// admin and staff only
		order.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("ADM", "STF"))
		{
			order.GET("", adaptors.OrderHandler.GetAllOrder)
			order.GET("/:id", adaptors.OrderHandler.GetOrderDetail)
			order.PUT("/:id/process", adaptors.OrderHandler.ProcessOrder)
			order.PUT("/:id/cancel", adaptors.OrderHandler.CancelOrder)
		}
	}

	utils.Info("Order endpoint wired successfully",
		zap.Int("total_routes", 4),
		zap.String("base_path", "/api/v1/order"))
}

// wireCustomer wires customer order management endpoints
func wireCustomer(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	
	customerGroup := router.Group("/customer")
	
	userCustomer := customerGroup.Group("/:userId")
	{
		// cust only
		userCustomer.Use(middleware.Auth(cfg, authRepo), middleware.RequireRole("CUST"))
		{
			// addresses
			userCustomer.GET("/addresses", adaptors.CustomerHandler.GetMyAddresses)
			userCustomer.POST("/addresses", adaptors.CustomerHandler.AddAddress)
			userCustomer.PUT("/addresses/:id", adaptors.CustomerHandler.UpdateAddress)
			userCustomer.PUT("/addresses/:id/default", adaptors.CustomerHandler.SetDefaultAddress)
			userCustomer.DELETE("/addresses/:id", adaptors.CustomerHandler.DeleteAddress)

			// checkout and order
			userCustomer.GET("/checkout/preview", adaptors.CustomerHandler.PreviewCheckout)
			userCustomer.POST("/checkout", adaptors.CustomerHandler.CreateOrder)
			userCustomer.GET("/orders", adaptors.CustomerHandler.GetMyOrderHistory)
		}
	}

	utils.Info("Customer endpoint wired successfully",
		zap.Int("total_routes", 6),
		zap.String("base_path", "/api/v1/customer/:userId"))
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
		dashboard.GET("/export", adaptors.DashboardAdmin.ExportDashboardData)
	}

	utils.Info("Dashboard admin endpoints wired successfully",
		zap.Int("total_routes", 10),
		zap.String("base_path", "/api/v1/admin/dashboard"))

}

func wirePromotion(router *gin.RouterGroup, adaptors adaptor.Adaptor, cfg *utils.Config, authRepo *repository.AuthRepository) {
	promotions := router.Group("/promotions")
	{
		// Public routes
		promotions.GET("/active", adaptors.Promotion.GetActivePromotions)
		promotions.GET("/products-discount", adaptors.Promotion.GetProductsWithDiscount)
		promotions.GET("", adaptors.Promotion.GetAll)
		promotions.GET("/:id", adaptors.Promotion.GetByID)

		// Admin only routes
		adminPromotions := promotions.Group("")
		adminPromotions.Use(middleware.Auth(cfg, authRepo))
		adminPromotions.Use(middleware.RequireRole("ADM"))
		{
			adminPromotions.POST("", adaptors.Promotion.Create)
			adminPromotions.PUT("/:id", adaptors.Promotion.Update)
			adminPromotions.DELETE("/:id", adaptors.Promotion.Delete)
			adminPromotions.POST("/:id/products", adaptors.Promotion.AddProducts)
			adminPromotions.DELETE("/:id/products", adaptors.Promotion.RemoveProducts)
		}
	}

	utils.Info("Promotion endpoints wired successfully",
		zap.Int("total_routes", 9),
		zap.String("base_path", "/api/v1/promotions"))
}

// notImplemented is a temporary handler for routes not yet implemented
func notImplemented(feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.ErrorResponse(c, http.StatusNotImplemented, "Not implemented yet", gin.H{
			"feature": feature,
		})
	}
}
