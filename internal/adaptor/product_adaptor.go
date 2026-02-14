package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProductHandler struct {
	productUsecase usecase.ProductUsecaseInterface
}

func NewProductHandler(productUsecase usecase.ProductUsecaseInterface) *ProductHandler {
	return &ProductHandler{
		productUsecase: productUsecase,
	}
}

func (h *ProductHandler) GetAllProduct(c *gin.Context) {
	utils.Debug("Get all product endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("query", c.Request.URL.RawQuery),
		zap.String("client_ip", c.ClientIP()))

	var filter dto.FilterRequest

	if err := c.ShouldBindQuery(&filter); err != nil {
		utils.Error("Invalid query parameters",
			zap.Error(err),
			zap.String("query", c.Request.URL.RawQuery))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Get all product request validated",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit))

	result, err := h.productUsecase.GetAllProduct(c.Request.Context(), filter)
	if err != nil {
		utils.Error("Failed to get product list",
			zap.Error(err),
			zap.Int("page", filter.Page),
			zap.Int("limit", filter.Limit))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get product list", nil)
		return
	}

	utils.Info("Product list retrieved successfully",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit),
		zap.Int("total_items", result.TotalItems),
		zap.Int("total_pages", result.TotalPages))

	utils.SuccessResponse(c, http.StatusOK, "Product list retrieved successfully", result)
}

func (h *ProductHandler) GetProductByID(c *gin.Context) {
	productId := c.Param("id")

	utils.Debug("Get product by id endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("product_id", productId),
		zap.String("client_ip", c.ClientIP()))

	result, err := h.productUsecase.GetProductByID(c.Request.Context(), productId)
	if err != nil {
		utils.Error("Failed to get product by id",
			zap.Error(err),
			zap.String("product_id", productId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get product by id", nil)
		return
	}

	utils.Info("Product by id retrieved successfully",
		zap.String("product_id", productId))

	utils.SuccessResponse(c, http.StatusOK, "Product by id retrieved successfully", result)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req dto.ProductCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create product",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create product request validated",
		zap.String("name", req.Name),
		zap.String("description", req.Description))

	product, err := h.productUsecase.CreateProduct(c.Request.Context(), req)
	if err != nil {
		utils.Error("Failed to create product",
			zap.Error(err),
			zap.String("name", req.Name))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create product", nil)
		return
	}

	utils.Info("Product created successfully",
		zap.String("product_id", product.ID),
		zap.String("name", product.Name),
		zap.String("description", product.Description))

	categoryName := ""
	if product.Category != nil {
		categoryName = product.Category.Name
	}

	response := dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Category:    categoryName,
		SKU:         product.SKU,
		Stock:       product.InitialStock,
		Description: product.Description,
		Price:       product.BasePrice,
		IsPublished: product.IsPublished,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Product created successfully.", response)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	productId := c.Param("id")

	utils.Info("Update product endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", productId))

	var req dto.ProductUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for update product",
			zap.Error(err),
			zap.String("product_id", productId))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Update product request validated",
		zap.String("product_id", productId))

	product, err := h.productUsecase.UpdateProduct(c.Request.Context(), productId, req)
	if err != nil {
		if err.Error() == "product not found" {
			utils.Warn("Update product failed: product not found",
				zap.String("product_id", productId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to update product",
			zap.Error(err),
			zap.String("product_id", productId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update product", nil)
		return
	}

	utils.Info("product updated successfully",
		zap.String("product_id", productId))

	response := dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Slug:        product.Slug,
		CategoryID:  product.CategoryID,
		Category:    product.Category.Name,
		SKU:         product.SKU,
		Stock:       product.InitialStock,
		Description: product.Description,
		Price:       product.BasePrice,
		IsPublished: product.IsPublished,
		IsFeatured:  product.IsFeatured,
	}

	utils.SuccessResponse(c, http.StatusOK, "Product updated successfully", response)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	productId := c.Param("id")

	utils.Info("Delete product endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("product_id", productId))

	err := h.productUsecase.DeleteProduct(c.Request.Context(), productId)
	if err != nil {
		if err.Error() == "product not found" {
			utils.Warn("Delete product failed: not found",
				zap.String("product_id", productId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete product",
			zap.Error(err),
			zap.String("product_id", productId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete product", nil)
		return
	}

	utils.Info("Product deleted successfully",
		zap.String("product_id", productId))

	utils.SuccessResponse(c, http.StatusOK, "Product deleted successfully", nil)
}
