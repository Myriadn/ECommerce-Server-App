package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductVariantHandler struct {
	productVariantUsecase usecase.ProductVariantUsecaseInterface
}

func NewProductVariantHandler(productVariantUsecase usecase.ProductVariantUsecaseInterface) *ProductVariantHandler {
	return &ProductVariantHandler{
		productVariantUsecase: productVariantUsecase,
	}
}

func (h *ProductVariantHandler) GetAllProductVariant(c *gin.Context) {
	productId := c.Param("id")

	utils.Debug("Get all product variant endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("query", c.Request.URL.RawQuery),
		zap.String("client_ip", c.ClientIP()))

	result, err := h.productVariantUsecase.GetAllProductVariant(c.Request.Context(), productId)
	if err != nil {
		utils.Error("Failed to get product variant list",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get product variant list", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product variant list retrieved successfully", result)
}

func (h *ProductVariantHandler) CreateProductVariant(c *gin.Context) {
	productId := c.Param("id")

	var req dto.ProductVariantCreate

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create product variant",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create product variant request validated",
		zap.String("name", req.Title))

	productVariant, err := h.productVariantUsecase.CreateProductVariant(c.Request.Context(), productId, req)
	if err != nil {
		utils.Error("Failed to create product variant",
			zap.Error(err),
			zap.String("name", req.Title))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product variant", nil)
		return
	}

	utils.Info("Product variant created successfully",
		zap.String("product_variant_id", productVariant.ID),
		zap.String("name", productVariant.Title))

	response := dto.ProductVariantResponse{
		ID:              productVariant.ID,
		ProductID:       productId,
		Name:            productVariant.Name,
		SKU:             productVariant.SKU,
		Stock:           productVariant.Stock,
		PriceAdjustment: productVariant.PriceAdjustment,
		Color:           productVariant.Color,
		Size:            productVariant.Size,
		Title:           productVariant.Title,
		Type:            productVariant.Type,
		IsActive:        productVariant.IsActive,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product variant created successfully.", response)
}

func (h *ProductVariantHandler) DeleteProductVariant(c *gin.Context) {
	productVariantId := c.Param("productVariantId")

	utils.Info("Delete product variant endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("product_variant_id", productVariantId))

	err := h.productVariantUsecase.DeleteProductVariant(c.Request.Context(), productVariantId)
	if err != nil {
		if err.Error() == "product variant not found" {
			utils.Warn("Delete product variant failed: not found",
				zap.String("product_variant_id", productVariantId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete product variant",
			zap.Error(err),
			zap.String("product_variant_id", productVariantId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete product variant", nil)
		return
	}

	utils.Info("Product variant deleted successfully",
		zap.String("product_variant_id", productVariantId))

	utils.SuccessResponse(c, http.StatusOK, "Product variant deleted successfully", nil)
}
