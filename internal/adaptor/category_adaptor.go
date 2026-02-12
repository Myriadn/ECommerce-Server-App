package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CategoryHandler struct {
	categoryUsecase usecase.CategoryUsecaseInterface
}

func NewCategoryHandler(categoryUsecase usecase.CategoryUsecaseInterface) *CategoryHandler {
	return &CategoryHandler{
		categoryUsecase: categoryUsecase,
	}
}

func (h *CategoryHandler) GetAllCategory(c *gin.Context) {
	utils.Debug("Get all category endpoint called",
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
			"error":err.Error(),
		})
		return
	}

	utils.Debug("Get all category request validated",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit))

	result, err := h.categoryUsecase.GetAllCategory(c.Request.Context(), filter)
	if err != nil {
		utils.Error("Failed to get category list",
			zap.Error(err),
			zap.Int("page", filter.Page),
			zap.Int("limit", filter.Limit))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get category list", nil)
		return
	}

	utils.Info("Category list retrieved successfully",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit),
		zap.Int("total_items", result.TotalItems),
		zap.Int("total_pages", result.TotalPages))

	utils.SuccessResponse(c, http.StatusOK, "Category list retrieved successfully", result)
}

func (h *CategoryHandler) CreateCategory(c *gin.Context) {
	var req dto.CategoryCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create category",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create category request validated",
		zap.String("name", req.Name),
		zap.String("description", req.Description),
		zap.String("icon_url", req.IconURL))

	category, err := h.categoryUsecase.CreateCategory(c.Request.Context(), req)
	if err != nil {
		utils.Error("Failed to create category",
			zap.Error(err),
			zap.String("name", req.Name))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create category", nil)
		return
	}

	utils.Info("Category created successfully",
		zap.String("category_id", category.ID),
		zap.String("name", category.Name),
		zap.String("description", category.Description),
		zap.String("icon_url", category.IconURL))

	response := dto.CategoryResponse{
		ID: category.ID,
		Name: category.Name,
		Description: category.Description,
		IconURL: category.IconURL,
		IsActive: category.IsActive,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Category created successfully.", response)
}

func (h *CategoryHandler) UpdateCategory(c *gin.Context) {
	categoryId := c.Param("id")

	utils.Info("Update category endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", categoryId))
	
	var req dto.CategoryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for update category",
			zap.Error(err),
			zap.String("category_id", categoryId))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Update category request validated",
		zap.String("category_id", categoryId))

	category, err := h.categoryUsecase.UpdateCategory(c.Request.Context(), categoryId, req)
	if err != nil {
		if err.Error() == "category not found" {
			utils.Warn("Update category failed: category not found",
				zap.String("category_id", categoryId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to update category",
			zap.Error(err),
			zap.String("category_id", categoryId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update category", nil)
		return
	}

	utils.Info("category updated successfully",
		zap.String("category_id", categoryId))

	response := dto.CategoryResponse{
		ID: category.ID,
		Name: category.Name,
		Description: category.Description,
		IconURL: category.IconURL,
		IsActive: category.IsActive,
	}

	utils.SuccessResponse(c, http.StatusOK, "Category updated successfully", response)
}

func (h *CategoryHandler) DeleteCategory(c *gin.Context) {
	categoryId := c.Param("id")

	utils.Info("Delete category endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("category_id", categoryId))

	err := h.categoryUsecase.DeleteCategory(c.Request.Context(), categoryId)
	if err != nil {
		if err.Error() == "category not found" {
			utils.Warn("Delete category failed: not found",
				zap.String("category_id", categoryId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete category",
			zap.Error(err),
			zap.String("category_id", categoryId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete category", nil)
		return
	}

	utils.Info("Category deleted successfully",
		zap.String("category_id", categoryId))

	utils.SuccessResponse(c, http.StatusOK, "Category deleted successfully", nil)
}