package adaptor

import (
	"net/http"

	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	utils.Debug("Health check endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("client_ip", c.ClientIP()))

	utils.SuccessResponse(c, http.StatusOK, "Service is healthy", gin.H{
		"status":  "ok",
		"service": "ecommerce-api",
	})

	utils.Debug("Health check response sent successfully")
}

func (h *HealthHandler) Ping(c *gin.Context) {
	utils.Debug("Ping endpoint called",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
		zap.String("client_ip", c.ClientIP()))

	utils.SuccessResponse(c, http.StatusOK, "pong", gin.H{
		"timestamp": "ok",
	})

	utils.Debug("Ping response sent successfully")
}
