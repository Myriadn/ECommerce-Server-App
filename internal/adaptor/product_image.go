package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductImageHandler struct {
	productImageUsecase usecase.ProductImageUsecaseInterface
}

func NewProductImageHandler(productImageUsecase usecase.ProductImageUsecaseInterface) *ProductImageHandler {
	return &ProductImageHandler{
		productImageUsecase: productImageUsecase,
	}
}

func (h *ProductImageHandler) GetAllProductImage(c *gin.Context) {
	productId := c.Param("id")

	utils.Debug("Get all product image endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("query", c.Request.URL.RawQuery),
		zap.String("client_ip", c.ClientIP()))

	result, err := h.productImageUsecase.GetAllProductImage(c.Request.Context(), productId)
	if err != nil {
		utils.Error("Failed to get product image list",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get product image list", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Product image list retrieved successfully", result)
}

func (h *ProductImageHandler) CreateProductImage(c *gin.Context) {
	productId := c.Param("id")

	var req dto.ProductImageCreate

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create product image",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create product image request validated",
		zap.String("name", req.ImageURL))

	productImage, err := h.productImageUsecase.CreateProductImage(c.Request.Context(), productId, req)
	if err != nil {
		utils.Error("Failed to create product image",
			zap.Error(err),
			zap.String("image_url", req.ImageURL))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product image", nil)
		return
	}

	utils.Info("Product image created successfully",
		zap.String("product_image_id", productImage.ID),
		zap.String("image_url", productImage.ImageURL))

	response := dto.ProductImageResponse{
		ID:        productImage.ID,
		ProductID: productId,
		ImageURL:  productImage.ImageURL,
		AltText:   productImage.AltText,
		IsPrimary: productImage.IsPrimary,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product image created successfully.", response)
}

func (h *ProductImageHandler) DeleteProductImage(c *gin.Context) {
	productImageId := c.Param("productImageId")

	utils.Info("Delete product image endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("product_image_id", productImageId))

	err := h.productImageUsecase.DeleteProductImage(c.Request.Context(), productImageId)
	if err != nil {
		if err.Error() == "product image not found" {
			utils.Warn("Delete product image failed: not found",
				zap.String("product_image_id", productImageId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete product image",
			zap.Error(err),
			zap.String("product_image_id", productImageId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete product image", nil)
		return
	}

	utils.Info("Product image deleted successfully",
		zap.String("product_image_id", productImageId))

	utils.SuccessResponse(c, http.StatusOK, "Product image deleted successfully", nil)
}
