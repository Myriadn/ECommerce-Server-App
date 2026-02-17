package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CustomerHandler struct {
	customerUsecase usecase.CustomerUsecaseInterface
}

func NewCustomerHandler(u usecase.CustomerUsecaseInterface) *CustomerHandler {
	return &CustomerHandler{
		customerUsecase: u,
	}
}

func (h *CustomerHandler) validateUserAccess(c *gin.Context) (string, bool) {

	paramUserID := c.Param("userId")

	tokenUserIDInterface, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized: Token missing", nil)
		return "", false
	}
	tokenUserID := tokenUserIDInterface.(string)

	if paramUserID != tokenUserID {
		utils.Warn("Unauthorized customer resource access attempt",
			zap.String("param_user_id", paramUserID),
			zap.String("token_user_id", tokenUserID))
		utils.ErrorResponse(c, http.StatusForbidden, "You are not allowed to access this resource", nil)
		return "", false
	}

	return paramUserID, true
}

func (h *CustomerHandler) GetMyAddresses(c *gin.Context) {

	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	utils.Debug("Get my addresses endpoint called", zap.String("user_id", userID))

	result, err := h.customerUsecase.GetMyAddresses(c.Request.Context(), userID)
	if err != nil {
		utils.Error("Failed to get addresses", zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get addresses", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Addresses retrieved successfully", result)
}

func (h *CustomerHandler) AddAddress(c *gin.Context) {
	
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	var req dto.AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for add address", zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{"error": err.Error()})
		return
	}

	address, err := h.customerUsecase.AddAddress(c.Request.Context(), userID, req)
	if err != nil {
		utils.Error("Failed to add address", zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add address", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Address added successfully", address)
}

func (h *CustomerHandler) UpdateAddress(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	addressID := c.Param("id")

	var req dto.AddressUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{"error": err.Error()})
		return
	}

	address, err := h.customerUsecase.UpdateAddress(c.Request.Context(), userID, addressID, req)
	if err != nil {
		if err.Error() == "address not found or unauthorized" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update address", nil)
		return
	}

	response := dto.AddressResponse{
		ID: address.ID,
		Label: address.Label,
		RecipientName: address.RecipientName,
		PhoneNumber: address.PhoneNumber,
		FullAddress: address.FullAddress,
		City: address.City,
		IsDefault: address.IsDefault,
	}

	utils.SuccessResponse(c, http.StatusOK, "Address updated successfully", response)

}

func (h *CustomerHandler) SetDefaultAddress(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	addressID := c.Param("id")

	if err := h.customerUsecase.SetDefaultAddress(c.Request.Context(), userID, addressID); err != nil {
		utils.Error("Failed to set default address", zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to set default address", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Default address set successfully", nil)
}

func (h *CustomerHandler) DeleteAddress(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	addressID := c.Param("id")

	err := h.customerUsecase.DeleteAddress(c.Request.Context(), userID, addressID)
	if err != nil {
		if err.Error() == "address not found or unauthorized" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete address", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Address deleted successfully", nil)
}

func (h *CustomerHandler) PreviewCheckout(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	result, err := h.customerUsecase.PreviewCheckout(c.Request.Context(), userID)
	if err != nil {
		utils.Error("Failed to preview checkout", zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Checkout preview generated successfully", result)
}

func (h *CustomerHandler) CreateOrder(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create order", zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{"error": err.Error()})
		return
	}

	order, err := h.customerUsecase.CreateOrder(c.Request.Context(), userID, req)
	if err != nil {
		utils.Error("Failed to create order", zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Order created successfully", gin.H{
		"order_id":     order.ID,
		"order_number": order.OrderNumber,
	})
}

func (h *CustomerHandler) GetMyOrderHistory(c *gin.Context) {
	userID, ok := h.validateUserAccess(c)
	if !ok { return }

	result, err := h.customerUsecase.GetMyOrderHistory(c.Request.Context(), userID)
	if err != nil {
		utils.Error("Failed to get order history", zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get order history", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Order history retrieved successfully", result)
}