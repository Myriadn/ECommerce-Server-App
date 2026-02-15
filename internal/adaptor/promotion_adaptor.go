package adaptor

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type PromotionHandler struct {
	usecase *usecase.PromotionUseCase
}

func NewPromotionHandler(usecase *usecase.PromotionUseCase) *PromotionHandler {
	return &PromotionHandler{
		usecase: usecase,
	}
}

func (h *PromotionHandler) Create(c *gin.Context) {
	var req dto.CreatePromotionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()
	response, err := h.usecase.Create(ctx, &req)
	if err != nil {
		utils.Error("Failed to create promotion", zap.Error(err))
		if err.Error() == "promotion code already exists" ||
			err.Error() == "percentage discount cannot exceed 100" ||
			err.Error() == "end date must be after start date" ||
			err.Error() == "product IDs are required for product scope promotions" {
			utils.BadRequestResponse(c, err.Error(), nil)
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Promotion created successfully", response)
}

func (h *PromotionHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	ctx := context.Background()
	response, err := h.usecase.GetByID(ctx, id)
	if err != nil {
		if err.Error() == "promotion not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Promotion retrieved successfully", response)
}

func (h *PromotionHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	var isActive *bool
	if activeStr := c.Query("is_active"); activeStr != "" {
		active := activeStr == "true"
		isActive = &active
	}

	scope := c.Query("scope")

	ctx := context.Background()
	response, err := h.usecase.GetAll(ctx, page, pageSize, isActive, scope)
	if err != nil {
		utils.Error("Failed to get promotions", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessWithMeta(c, http.StatusOK, "Promotions retrieved successfully", response.Data, response.Pagination)
}

func (h *PromotionHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdatePromotionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()
	response, err := h.usecase.Update(ctx, id, &req)
	if err != nil {
		if err.Error() == "promotion not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "promotion code already exists" ||
			err.Error() == "percentage discount cannot exceed 100" ||
			err.Error() == "end date must be after start date" {
			utils.BadRequestResponse(c, err.Error(), nil)
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Promotion updated successfully", response)
}

func (h *PromotionHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	ctx := context.Background()
	if err := h.usecase.Delete(ctx, id); err != nil {
		if err.Error() == "promotion not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Promotion deleted successfully", nil)
}

func (h *PromotionHandler) AddProducts(c *gin.Context) {
	id := c.Param("id")

	var req dto.AddProductsToPromotionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()
	if err := h.usecase.AddProducts(ctx, id, &req); err != nil {
		if err.Error() == "promotion not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "can only add products to product-scoped promotions" ||
			err.Error() == "one or more products not found" {
			utils.BadRequestResponse(c, err.Error(), nil)
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products added to promotion successfully", nil)
}

func (h *PromotionHandler) RemoveProducts(c *gin.Context) {
	id := c.Param("id")

	var req dto.RemoveProductsFromPromotionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()
	if err := h.usecase.RemoveProducts(ctx, id, &req); err != nil {
		if err.Error() == "promotion not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "can only remove products from product-scoped promotions" {
			utils.BadRequestResponse(c, err.Error(), nil)
			return
		}
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Products removed from promotion successfully", nil)
}

func (h *PromotionHandler) GetActivePromotions(c *gin.Context) {
	ctx := context.Background()
	response, err := h.usecase.GetActivePromotions(ctx)
	if err != nil {
		utils.Error("Failed to get active promotions", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Active promotions retrieved successfully", response)
}

func (h *PromotionHandler) GetProductsWithDiscount(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	ctx := context.Background()
	products, total, err := h.usecase.GetProductsWithDiscount(ctx, page, pageSize)
	if err != nil {
		utils.Error("Failed to get products with discount", zap.Error(err))
		utils.InternalServerErrorResponse(c, err.Error(), nil)
		return
	}

	totalPages := int(float64(total) / float64(pageSize))
	if int(total)%pageSize != 0 {
		totalPages++
	}

	pagination := dto.PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}

	utils.SuccessWithMeta(c, http.StatusOK, "Products with discount retrieved successfully", products, pagination)
}
