package adaptor

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/internal/usecase"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type AuthHandler struct {
	usecase *usecase.AuthUseCase
	config  *utils.Config
}

func NewAuthHandler(usecase *usecase.AuthUseCase, config *utils.Config) *AuthHandler {
	return &AuthHandler{
		usecase: usecase,
		config:  config,
	}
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

	h.setAuthCookies(c, response.AccessToken, response.RefreshToken)

	utils.SuccessResponse(c, http.StatusCreated, "User registered successfully", gin.H{
		"user": response.User,
	})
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
		utils.Warn("Login failed", zap.String("email", req.Email), zap.String("reason", err.Error()))
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	h.setAuthCookies(c, response.AccessToken, response.RefreshToken)

	utils.Info("User logged in", zap.String("email", req.Email))
	utils.SuccessResponse(c, http.StatusOK, "Login successful", gin.H{
		"user": response.User,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	accessToken := h.getAccessTokenFromCookie(c)
	if accessToken == "" {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			accessToken = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if accessToken == "" {
		utils.UnauthorizedResponse(c, "Access token required")
		return
	}

	refreshToken := h.getRefreshTokenFromCookie(c)
	if refreshToken == "" {
		utils.BadRequestResponse(c, "Refresh token required", nil)
		return
	}

	ctx := context.Background()

	if err := h.usecase.Logout(ctx, accessToken, refreshToken); err != nil {
		utils.Error("Logout failed", zap.Error(err))
		utils.InternalServerErrorResponse(c, "Failed to logout", nil)
		return
	}

	h.clearAuthCookies(c)

	utils.SuccessResponse(c, http.StatusOK, "Logout successful", nil)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	refreshToken := h.getRefreshTokenFromCookie(c)
	if refreshToken == "" {
		var req dto.RefreshTokenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			utils.BadRequestResponse(c, "Refresh token required", err.Error())
			return
		}
		refreshToken = req.RefreshToken
	}

	ctx := context.Background()

	response, err := h.usecase.RefreshToken(ctx, refreshToken)
	if err != nil {
		utils.UnauthorizedResponse(c, err.Error())
		return
	}

	h.setAuthCookies(c, response.AccessToken, response.RefreshToken)

	utils.SuccessResponse(c, http.StatusOK, "Token refreshed successfully", gin.H{
		"user": response.User,
	})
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

func (h *AuthHandler) setAuthCookies(c *gin.Context, accessToken, refreshToken string) {
	domain := ""
	if h.config.App.Env == "production" {
		domain = ".yourdomain.com"
	}

	c.SetCookie(
		"access_token",
		accessToken,
		int(h.config.JWT.AccessTokenExpire.Seconds()),
		"/",
		domain,
		h.config.App.Env == "production",
		true,
	)

	c.SetCookie(
		"refresh_token",
		refreshToken,
		int(h.config.JWT.RefreshTokenExpire.Seconds()),
		"/",
		domain,
		h.config.App.Env == "production",
		true,
	)
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	domain := ""
	if h.config.App.Env == "production" {
		domain = ".yourdomain.com"
	}

	c.SetCookie("access_token", "", -1, "/", domain, h.config.App.Env == "production", true)
	c.SetCookie("refresh_token", "", -1, "/", domain, h.config.App.Env == "production", true)
}

func (h *AuthHandler) getAccessTokenFromCookie(c *gin.Context) string {
	token, _ := c.Cookie("access_token")
	return token
}

func (h *AuthHandler) getRefreshTokenFromCookie(c *gin.Context) string {
	token, _ := c.Cookie("refresh_token")
	return token
}
