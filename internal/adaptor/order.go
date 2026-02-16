package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type OrderHandler struct {
	orderUsecase usecase.OrderUsecaseInterface
}

func NewOrderHandler(orderUsecase usecase.OrderUsecaseInterface) *OrderHandler {
	return &OrderHandler{
		orderUsecase: orderUsecase,
	}
}

func (h *OrderHandler) GetAllOrder(c *gin.Context) {
	utils.Debug("Get all order endpoint called",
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

	utils.Debug("Get all order request validated",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit))

	result, err := h.orderUsecase.GetAllOrder(c.Request.Context(), filter)
	if err != nil {
		utils.Error("Failed to get order list",
			zap.Error(err),
			zap.Int("page", filter.Page),
			zap.Int("limit", filter.Limit))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get order list", nil)
		return
	}

	utils.Info("Order list retrieved successfully",
		zap.Int("page", filter.Page),
		zap.Int("limit", filter.Limit),
		zap.Int("total_items", result.TotalItems),
		zap.Int("total_pages", result.TotalPages))

	utils.SuccessResponse(c, http.StatusOK, "Order list retrieved successfully", result)
}

func (h *OrderHandler) GetOrderDetail(c *gin.Context) {
	orderId := c.Param("id")

	utils.Debug("Get order detail endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("order_id", orderId))

	result, err := h.orderUsecase.GetOrderDetail(c.Request.Context(), orderId)
	if err != nil {
		if err.Error() == "order not found" {
			utils.Warn("Get order detail failed: not found",
				zap.String("order_id", orderId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to get order detail",
			zap.Error(err),
			zap.String("order_id", orderId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get order detail", nil)
		return
	}

	utils.Info("Order detail retrieved successfully", zap.String("order_id", orderId))
	utils.SuccessResponse(c, http.StatusOK, "Order detail retrieved successfully", result)
}

func (h *OrderHandler) ProcessOrder(c *gin.Context) {
	orderId := c.Param("id")

	utils.Info("Process order endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("order_id", orderId))

	var req dto.ProcessOrderRequest
	_ = c.ShouldBindJSON(&req) 

	err := h.orderUsecase.ProcessOrder(c.Request.Context(), orderId, req)
	if err != nil {
		if err.Error() == "order not found" {
			utils.Warn("Process order failed: not found", zap.String("order_id", orderId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to process order",
			zap.Error(err),
			zap.String("order_id", orderId))
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Info("Order processed successfully", zap.String("order_id", orderId))
	utils.SuccessResponse(c, http.StatusOK, "Order processed successfully", nil)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderId := c.Param("id")

	utils.Info("Cancel order endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("order_id", orderId))

	var req dto.CancelOrderRequest
	_ = c.ShouldBindJSON(&req) 

	err := h.orderUsecase.CancelOrder(c.Request.Context(), orderId, req)
	if err != nil {
		if err.Error() == "order not found" {
			utils.Warn("Cancel order failed: not found", zap.String("order_id", orderId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to cancel order",
			zap.Error(err),
			zap.String("order_id", orderId))
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Info("Order canceled successfully", zap.String("order_id", orderId))
	utils.SuccessResponse(c, http.StatusOK, "Order canceled successfully", nil)
}