package wire

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"project-app-ecommerce-golang-tim-ubuntu/internal/adaptor"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/middleware"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

// Wiring initializes all routes with dependency injection
func Wiring(repo repository.Repository, cfg *utils.Config) *gin.Engine {
	// Set Gin mode based on environment
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middlewares
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg))

	// Health check routes (no version prefix)
	wireHealth(router)

	// API v1 routes
	// apiV1 := router.Group("/api/v1")
	// wireAuth(apiV1, repo)
	// wireProducts(apiV1, repo)
	// wireCategories(apiV1, repo)

	return router
}

// wireHealth wires health check endpoints
func wireHealth(router *gin.Engine) {
	handler := adaptor.NewHealthHandler()
	router.GET("/health", handler.HealthCheck)
	router.GET("/ping", handler.Ping)
}

// wireAuth wires authentication endpoints
// func wireAuth(router *gin.RouterGroup, repo repository.Repository) {
// 	// TODO: Implement when auth usecase ready
// 	auth := router.Group("/auth")
// 	{
// 		auth.POST("/register", notImplemented("Register"))
// 		auth.POST("/login", notImplemented("Login"))
// 		auth.POST("/logout", notImplemented("Logout"))
// 		auth.POST("/refresh", notImplemented("Refresh Token"))
// 		auth.POST("/forgot-password", notImplemented("Forgot Password"))
// 		auth.POST("/reset-password", notImplemented("Reset Password"))
// 	}
// }

// wireProducts wires product endpoints
// func wireProducts(router *gin.RouterGroup, repo repository.Repository) {
// 	// TODO: Implement when product usecase ready
// 	products := router.Group("/products")
// 	{
// 		products.GET("", notImplemented("Get All Products"))
// 		products.GET("/:id", notImplemented("Get Product Detail"))

// 		// Admin only routes
// 		adminProducts := products.Group("")
// 		adminProducts.Use(middleware.Auth) // TODO: Add role check middleware
// 		{
// 			adminProducts.POST("", notImplemented("Create Product"))
// 			adminProducts.PUT("/:id", notImplemented("Update Product"))
// 			adminProducts.DELETE("/:id", notImplemented("Delete Product"))
// 		}
// 	}
// }

// wireCategories wires category endpoints
// func wireCategories(router *gin.RouterGroup, repo repository.Repository) {
// 	// TODO: Implement when category usecase ready
// 	categories := router.Group("/categories")
// 	{
// 		categories.GET("", notImplemented("Get All Categories"))
// 		categories.GET("/:id", notImplemented("Get Category Detail"))
// 	}
// }

// notImplemented is a temporary handler for routes not yet implemented
func notImplemented(feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		utils.ErrorResponse(c, http.StatusNotImplemented, "Not implemented yet", gin.H{
			"feature": feature,
		})
	}
}
