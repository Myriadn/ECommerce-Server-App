package adaptor

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type AuthHandler struct {
	usecase *usecase.AuthUseCase
}

func NewAuthHandler(usecase *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{usecase: usecase}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.WithValue(context.Background(), "ip", c.ClientIP())

	response, err := h.usecase.Register(ctx, &req)
	if err != nil {
		utils.Error("Register failed", zap.Error(err), zap.String("email", req.Email))
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", response)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.WithValue(context.Background(), "ip", c.ClientIP())

	response, err := h.usecase.Login(ctx, &req)
	if err != nil {
		utils.Error("Login failed", zap.Error(err), zap.String("email", req.Email))
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	utils.Info("User logged in", zap.String("email", req.Email))
	utils.SuccessResponse(c, http.StatusOK, "Login successful", response)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		utils.UnauthorizedResponse(c, "User not found in context")
		return
	}

	ctx := context.Background()

	if err := h.usecase.LogoutAllSessions(ctx, userID.(string)); err != nil {
		utils.Error("Logout failed", zap.Error(err))
		utils.InternalServerErrorResponse(c, "Failed to logout", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()

	response, err := h.usecase.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Token refreshed successfully", response)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()

	if err := h.usecase.ForgotPassword(ctx, &req); err != nil {
		utils.InternalServerErrorResponse(c, "Failed to process request", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password reset instructions sent to email", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()

	if err := h.usecase.ResetPassword(ctx, &req); err != nil {
		utils.BadRequestResponse(c, err.Error(), nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Password reset successfully", nil)
}

func (h *AuthHandler) CheckEmail(c *gin.Context) {
	var req dto.CheckEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body", err.Error())
		return
	}

	ctx := context.Background()

	exists, err := h.usecase.CheckEmail(ctx, req.Email)
	if err != nil {
		utils.InternalServerErrorResponse(c, "Failed to check email", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Email check successful", gin.H{
		"exists": exists,
	})
}
