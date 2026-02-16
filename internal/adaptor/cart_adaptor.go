package adaptor

import (
	"net/http"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CartHandler struct {
	cartUsecase usecase.CartUsecaseInterface
}

func NewCartHandler(cartUsecase usecase.CartUsecaseInterface) *CartHandler {
	return &CartHandler{cartUsecase: cartUsecase}
}

func (h *CartHandler) validateUserAccess(c *gin.Context) (string, bool) {
	
	paramUserID := c.Param("userId")

	
	tokenUserIDInterface, exists := c.Get("user_id")
	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unauthorized", nil)
		return "", false
	}
	tokenUserID := tokenUserIDInterface.(string)

	if paramUserID != tokenUserID {
		utils.Warn("Unauthorized cart access attempt", 
			zap.String("param_user_id", paramUserID), 
			zap.String("token_user_id", tokenUserID))
		utils.ErrorResponse(c, http.StatusForbidden, "You are not allowed to access this resource", nil)
		return "", false
	}

	return paramUserID, true
}

func (h *CartHandler) GetAllCart(c *gin.Context) {

	userId, ok := h.validateUserAccess(c)
	if !ok { return }

	utils.Debug("Get all cart endpoint called", zap.String("user_id", userId))

	result, err := h.cartUsecase.GetAllCart(c.Request.Context(), userId)
	if err != nil {
		utils.Error("Failed to get cart list", zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get cart list", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart list retrieved successfully", result)
}

func (h *CartHandler) CreateCart(c *gin.Context) {
	userId, ok := h.validateUserAccess(c)
	if !ok { return }

	var req dto.CartCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{"error": err.Error()})
		return
	}

	cart, err := h.cartUsecase.CreateCart(c.Request.Context(), userId, req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create cart", nil)
		return
	}

	response := dto.CartResponse{
		ID:        cart.ID,
		UserID:    cart.UserID,
		ProductID: cart.ProductID,
		Quantity:  cart.Quantity,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Cart created successfully.", response)
}

func (h *CartHandler) UpdateCart(c *gin.Context) {
	userId, ok := h.validateUserAccess(c)
	if !ok { return }
	
	cartId := c.Param("id")

	var req dto.CartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{"error": err.Error()})
		return
	}

	cart, err := h.cartUsecase.UpdateCart(c.Request.Context(), cartId, userId, req)
	if err != nil {
		if err.Error() == "cart not found or unauthorized" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart", nil)
		return
	}

	response := dto.CartResponse{
		ID:        cart.ID,
		UserID:    cart.UserID,
		ProductID: cart.ProductID,
		Quantity:  cart.Quantity,
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart updated successfully", response)
}

func (h *CartHandler) DeleteCart(c *gin.Context) {
	userId, ok := h.validateUserAccess(c)
	if !ok { return }
	
	cartId := c.Param("id")

	err := h.cartUsecase.DeleteCart(c.Request.Context(), cartId, userId)
	if err != nil {
		if err.Error() == "cart not found or unauthorized" {
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete cart", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart deleted successfully", nil)
}