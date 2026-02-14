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
	return &CartHandler{
		cartUsecase: cartUsecase,
	}
}

func (h *CartHandler) GetAllCart(c *gin.Context) {
	utils.Debug("Get all cart endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("query", c.Request.URL.RawQuery),
		zap.String("client_ip", c.ClientIP()))

	result, err := h.cartUsecase.GetAllCart(c.Request.Context())
	if err != nil {
		utils.Error("Failed to get cart list",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to get cart list", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart list retrieved successfully", result)
}

func (h *CartHandler) CreateCart(c *gin.Context) {
	var req dto.CartCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for create cart",
			zap.Error(err))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Create cart request validated",
		zap.String("product_id", req.ProductID),
		zap.Int("quantity", req.Quantity))

	userIDInterface, exists := c.Get("user_id")

	if !exists {
		utils.ErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return
	}

	userID := userIDInterface.(string)

	cart, err := h.cartUsecase.CreateCart(c.Request.Context(), userID, req)
	if err != nil {
		utils.Error("Failed to create cart",
			zap.Error(err),
			zap.String("product_id", req.ProductID))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create cart", nil)
		return
	}

	utils.Info("Cart created successfully",
		zap.String("cart_id", cart.ID),
		zap.String("product_id", cart.ProductID))

	response := dto.CartResponse{
		ID:        cart.ID,
		UserID:    cart.UserID,
		ProductID: cart.ProductID,
		Quantity:  cart.Quantity,
	}

	utils.SuccessResponse(c, http.StatusCreated, "Cart created successfully.", response)
}

func (h *CartHandler) UpdateCart(c *gin.Context) {
	cartId := c.Param("id")

	utils.Info("Update cart endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("staff_id", cartId))

	var req dto.CartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error("Invalid request body for update cart",
			zap.Error(err),
			zap.String("cart_id", cartId))
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", gin.H{
			"error": err.Error(),
		})
		return
	}

	utils.Debug("Update cart request validated",
		zap.String("cart_id", cartId))

	cart, err := h.cartUsecase.UpdateCart(c.Request.Context(), cartId, req)
	if err != nil {
		if err.Error() == "cart not found" {
			utils.Warn("Update cart failed: cart not found",
				zap.String("cart_id", cartId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to update cart",
			zap.Error(err),
			zap.String("cart_id", cartId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart", nil)
		return
	}

	utils.Info("cart updated successfully",
		zap.String("cart_id", cartId))

	response := dto.CartResponse{
		ID:        cart.ID,
		UserID:    cart.UserID,
		ProductID: cart.ProductID,
		Quantity:  cart.Quantity,
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart updated successfully", response)
}

func (h *CartHandler) DeleteCart(c *gin.Context) {
	cartId := c.Param("id")

	utils.Info("Delete cart endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("cart_id", cartId))

	err := h.cartUsecase.DeleteCart(c.Request.Context(), cartId)
	if err != nil {
		if err.Error() == "cart not found" {
			utils.Warn("Delete cart failed: not found",
				zap.String("cart_id", cartId))
			utils.ErrorResponse(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		utils.Error("Failed to delete cart",
			zap.Error(err),
			zap.String("cart_id", cartId))
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete cart", nil)
		return
	}

	utils.Info("Cart deleted successfully",
		zap.String("cart_id", cartId))

	utils.SuccessResponse(c, http.StatusOK, "Cart deleted successfully", nil)
}
