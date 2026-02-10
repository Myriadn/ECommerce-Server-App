package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type StaffHandler struct {
	staffUseCase usecase.StaffUseCaseInterface
}

func NewStaffHandler(staffUseCase usecase.StaffUseCaseInterface) *StaffHandler {
	return &StaffHandler{
		staffUseCase: staffUseCase,
	}
}

func (h *StaffHandler) CreateStaff(c *gin.Context) {
	utils.Info("Create staff endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("client_ip", c.ClientIP()))

	var req dto.CreateStaffRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create staff",
			zap.Error(err),
			zap.String("client_ip", c.ClientIP()))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create staff request validated",
		zap.String("email", req.Email),
		zap.String("name", req.Name))

	staff, err := h.staffUseCase.CreateStaff(c.Request.Context(), req)
	if err != nil {
		if err.Error() == "email already exists" {
			utils.Warn("Create staff failed: email already exists",
				zap.String("email", req.Email))
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), nil)
			return
		}
		if err.Error() == "role not found" || err.Error() == "role must be admin or staff" {
			utils.Warn("Create staff failed: invalid role",
				zap.String("role_id", req.RoleID),
				zap.String("error", err.Error()))
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.Error("Failed to create staff",
			zap.Error(err),
			zap.String("email", req.Email))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create staff", nil)
		return
	}

	utils.Info("Staff created successfully",
		zap.String("staff_id", staff.ID),
		zap.String("email", staff.Email),
		zap.String("name", staff.Name))

	utils.SuccessResponse(c, http.StatusCreated, "Staff created successfully. Password sent to email.", staff)
}

func (h *StaffHandler) UpdateStaff(c *gin.Context) {
	staffID := c.Param("id")

	utils.Info("Update staff endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", staffID),
		zap.String("client_ip", c.ClientIP()))

	var req dto.UpdateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for update staff",
			zap.Error(err),
			zap.String("staff_id", staffID))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Update staff request validated",
		zap.String("staff_id", staffID))

	staff, err := h.staffUseCase.UpdateStaff(c.Request.Context(), staffID, req)
	if err != nil {
		if err.Error() == "staff not found" {
			utils.Warn("Update staff failed: staff not found",
				zap.String("staff_id", staffID))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		if err.Error() == "email already exists" {
			utils.Warn("Update staff failed: email already exists",
				zap.String("staff_id", staffID))
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), nil)
			return
		}
		if err.Error() == "role not found" || err.Error() == "role must be admin or staff" {
			utils.Warn("Update staff failed: invalid role",
				zap.String("staff_id", staffID),
				zap.String("error", err.Error()))
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		utils.Error("Failed to update staff",
			zap.Error(err),
			zap.String("staff_id", staffID))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update staff", nil)
		return
	}

	utils.Info("Staff updated successfully",
		zap.String("staff_id", staffID),
		zap.String("email", staff.Email))

	utils.SuccessResponse(c, http.StatusOK, "Staff updated successfully", staff)
}

func (h *StaffHandler) GetStaffDetail(c *gin.Context) {
	staffID := c.Param("id")

	utils.Debug("Get staff detail endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", staffID),
		zap.String("client_ip", c.ClientIP()))

	staff, err := h.staffUseCase.GetStaffDetail(c.Request.Context(), staffID)
	if err != nil {
		if err.Error() == "staff not found" || err.Error() == "user is not staff or admin" {
			utils.Warn("Get staff detail failed: not found",
				zap.String("staff_id", staffID),
				zap.String("error", err.Error()))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to get staff detail",
			zap.Error(err),
			zap.String("staff_id", staffID))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get staff detail", nil)
		return
	}

	utils.Debug("Staff detail retrieved successfully",
		zap.String("staff_id", staffID),
		zap.String("email", staff.Email))

	utils.SuccessResponse(c, http.StatusOK, "Staff detail retrieved successfully", staff)
}

func (h *StaffHandler) DeleteStaff(c *gin.Context) {
	staffID := c.Param("id")

	utils.Info("Delete staff endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", staffID),
		zap.String("client_ip", c.ClientIP()))

	err := h.staffUseCase.DeleteStaff(c.Request.Context(), staffID)
	if err != nil {
		if err.Error() == "staff not found" {
			utils.Warn("Delete staff failed: not found",
				zap.String("staff_id", staffID))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete staff",
			zap.Error(err),
			zap.String("staff_id", staffID))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete staff", nil)
		return
	}

	utils.Info("Staff deleted successfully",
		zap.String("staff_id", staffID))

	utils.SuccessResponse(c, http.StatusOK, "Staff deleted successfully", nil)
}

func (h *StaffHandler) GetAllStaff(c *gin.Context) {
	utils.Debug("Get all staff endpoint called",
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

	utils.Debug("Get all staff request validated",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit),
		zap.String("sort_by", filter.SortBy),
		zap.String("search", filter.Search),
		zap.String("status", filter.Status))

	result, err := h.staffUseCase.GetAllStaff(c.Request.Context(), filter)
	if err != nil {
		utils.Error("Failed to get staff list",
			zap.Error(err),
			zap.Int("page", filter.Page),
			zap.Int("limit", filter.Limit))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get staff list", nil)
		return
	}

	utils.Info("Staff list retrieved successfully",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit),
		zap.Int("total_items", result.TotalItems),
		zap.Int("total_pages", result.TotalPages))

	utils.SuccessResponse(c, http.StatusOK, "Staff list retrieved successfully", result)
}
